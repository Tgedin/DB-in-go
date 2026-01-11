package main

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"sync"
)

// OpType represents the type of operation in the log
type OpType uint8

const (
	OpSet OpType = iota
	OpDel
)

// LogEntry represents a single operation in the append-only log
type LogEntry struct {
	Type  OpType
	Key   []byte
	Value []byte
}

// KVStore is a file-based key-value store with durability
type KVStore struct {
	mu       sync.Mutex        // Protects data and file access
	data     map[string][]byte // In-memory KV store
	logFile  *os.File          // Append-only log file
	logPath  string
}

// NewKVStore creates a new KV store and recovers from log if it exists
func NewKVStore(path string) (*KVStore, error) {
	kv := &KVStore{
		data:    make(map[string][]byte),
		logPath: path,
	}

	// Try to open existing log file for recovery
	if _, err := os.Stat(path); err == nil {
		fmt.Printf("[KV] Recovering from log: %s\n", path)
		if err := kv.recover(); err != nil {
			return nil, fmt.Errorf("recovery failed: %w", err)
		}
	}

	// Open log file for appending new entries
	fp, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0664)
	if err != nil {
		return nil, err
	}
	kv.logFile = fp

	return kv, nil
}

// recover reads the log and rebuilds the in-memory state
func (kv *KVStore) recover() error {
	fp, err := os.Open(kv.logPath)
	if err != nil {
		return err
	}
	defer fp.Close()

	fmt.Printf("[KV] Reading log entries...\n")

	for {
		// Read operation type (1 byte)
		var opType uint8
		if err := binary.Read(fp, binary.LittleEndian, &opType); err != nil {
			if err == io.EOF {
				break
			}
			return err
		}

		// Read key length
		var keyLen uint32
		if err := binary.Read(fp, binary.LittleEndian, &keyLen); err != nil {
			break // Incomplete entry, stop reading
		}

		// Read key
		key := make([]byte, keyLen)
		if _, err := io.ReadFull(fp, key); err != nil {
			break // Incomplete entry
		}

		// Read value length
		var valLen uint32
		if err := binary.Read(fp, binary.LittleEndian, &valLen); err != nil {
			break
		}

		// Read value
		value := make([]byte, valLen)
		if _, err := io.ReadFull(fp, value); err != nil {
			break
		}

		// Read checksum
		var checksum uint32
		if err := binary.Read(fp, binary.LittleEndian, &checksum); err != nil {
			break
		}

		// Validate checksum
		data := append([]byte{opType}, key...)
		data = append(data, value...)
		expectedChecksum := crc32.ChecksumIEEE(data)
		if expectedChecksum != checksum {
			fmt.Printf("[KV] ⚠️  Checksum mismatch, ignoring corrupted entry\n")
			break // Corrupted entry, stop reading
		}

		// Apply operation to in-memory state
		switch OpType(opType) {
		case OpSet:
			kv.data[string(key)] = append([]byte(nil), value...) // Copy value
			fmt.Printf("[KV]   SET %s = %v\n", string(key), string(value))
		case OpDel:
			delete(kv.data, string(key))
			fmt.Printf("[KV]   DEL %s\n", string(key))
		}
	}

	fmt.Printf("[KV] Recovery complete. %d keys in memory\n", len(kv.data))
	return nil
}

// writeEntry writes an entry to the log and fsyncs (durability)
func (kv *KVStore) writeEntry(entry LogEntry) error {
	// Prepare data for checksum
	data := []byte{uint8(entry.Type)}
	data = append(data, entry.Key...)
	data = append(data, entry.Value...)
	checksum := crc32.ChecksumIEEE(data)

	// Write to log: [opType][keyLen][key][valLen][value][checksum]
	if err := binary.Write(kv.logFile, binary.LittleEndian, uint8(entry.Type)); err != nil {
		return err
	}
	if err := binary.Write(kv.logFile, binary.LittleEndian, uint32(len(entry.Key))); err != nil {
		return err
	}
	if _, err := kv.logFile.Write(entry.Key); err != nil {
		return err
	}
	if err := binary.Write(kv.logFile, binary.LittleEndian, uint32(len(entry.Value))); err != nil {
		return err
	}
	if _, err := kv.logFile.Write(entry.Value); err != nil {
		return err
	}
	if err := binary.Write(kv.logFile, binary.LittleEndian, checksum); err != nil {
		return err
	}

	// fsync: make it durable on disk before confirming to user
	return kv.logFile.Sync()
}

// Set stores a key-value pair (durable)
func (kv *KVStore) Set(key, value []byte) error {
	kv.mu.Lock()
	defer kv.mu.Unlock()

	// Write to log (durable)
	entry := LogEntry{
		Type:  OpSet,
		Key:   append([]byte(nil), key...),  // Copy
		Value: append([]byte(nil), value...), // Copy
	}
	if err := kv.writeEntry(entry); err != nil {
		return err
	}

	// Update in-memory state only after log write succeeds
	kv.data[string(key)] = append([]byte(nil), value...)
	return nil
}

// Get retrieves a value by key
func (kv *KVStore) Get(key []byte) ([]byte, bool) {
	kv.mu.Lock()
	defer kv.mu.Unlock()

	val, exists := kv.data[string(key)]
	if !exists {
		return nil, false
	}
	return append([]byte(nil), val...), true // Return copy
}

// Del deletes a key
func (kv *KVStore) Del(key []byte) error {
	kv.mu.Lock()
	defer kv.mu.Unlock()

	// Write deletion to log
	entry := LogEntry{
		Type:  OpDel,
		Key:   append([]byte(nil), key...),
		Value: nil,
	}
	if err := kv.writeEntry(entry); err != nil {
		return err
	}

	// Remove from in-memory state
	delete(kv.data, string(key))
	return nil
}

// Close closes the log file
func (kv *KVStore) Close() error {
	kv.mu.Lock()
	defer kv.mu.Unlock()
	return kv.logFile.Close()
}

// Stats returns store statistics
func (kv *KVStore) Stats() {
	kv.mu.Lock()
	defer kv.mu.Unlock()
	fmt.Printf("[KV] Stats: %d keys in store\n", len(kv.data))
}
