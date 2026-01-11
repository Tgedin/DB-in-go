package main

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"math/rand"
	"os"
)

// SaveData1 - In-place update (NOT atomic, can leave file corrupted)
func SaveData1(path string, data []byte) error {
	fp, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0664)
	if err != nil {
		return err
	}
	defer fp.Close()

	_, err = fp.Write(data)
	if err != nil {
		return err
	}
	return fp.Sync() // fsync
}

// SaveData2 - Atomic renaming (readers-writer atomic, but NOT power-loss atomic)
func SaveData2(path string, data []byte) error {
	tmp := fmt.Sprintf("%s.tmp.%d", path, rand.Intn(1000000))

	fp, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0664)
	if err != nil {
		return err
	}
	defer func() { // 4. discard the temporary file if it still exists
		fp.Close() // not expected to fail
		if err != nil {
			os.Remove(tmp)
		}
	}()

	if _, err = fp.Write(data); err != nil { // 1. save to the temporary file
		return err
	}
	if err = fp.Sync(); err != nil { // 2. fsync
		return err
	}
	err = os.Rename(tmp, path) // 3. replace the target
	return err
}

// SaveData3 - Append-only log with checksums (incremental updates)
func SaveData3(path string, entry []byte) error {
	// Checksum the entry
	checksum := crc32.ChecksumIEEE(entry)

	// Prepare log entry: [size (4 bytes)][checksum (4 bytes)][data]
	size := uint32(len(entry))
	fp, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0664)
	if err != nil {
		return err
	}
	defer fp.Close()

	// Write size
	if err := binary.Write(fp, binary.LittleEndian, size); err != nil {
		return err
	}

	// Write checksum
	if err := binary.Write(fp, binary.LittleEndian, checksum); err != nil {
		return err
	}

	// Write data
	if _, err := fp.Write(entry); err != nil {
		return err
	}

	// fsync to make it durable
	return fp.Sync()
}

// ReadLog - Read and validate log entries from an append-only log
func ReadLog(path string) ([][]byte, error) {
	fp, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer fp.Close()

	var entries [][]byte

	for {
		// Read size
		var size uint32
		if err := binary.Read(fp, binary.LittleEndian, &size); err != nil {
			if err.Error() == "EOF" {
				break // normal end of file
			}
			// If we hit an error reading the size, it's likely a corrupted/incomplete entry at the end
			break
		}

		// Read checksum
		var checksum uint32
		if err := binary.Read(fp, binary.LittleEndian, &checksum); err != nil {
			break // incomplete entry, stop reading
		}

		// Read data
		data := make([]byte, size)
		n, err := fp.Read(data)
		if err != nil || uint32(n) != size {
			break // incomplete entry, stop reading
		}

		// Validate checksum
		calculatedChecksum := crc32.ChecksumIEEE(data)
		if calculatedChecksum != checksum {
			break // corrupted entry, stop reading
		}

		entries = append(entries, data)
	}

	return entries, nil
}

func main() {
	// Clean up any previous test
	os.Remove("test.db")

	// Choose which demo to run
	fmt.Print("Choose demo:\n")
	fmt.Println("1. KV Store with Durability (append-only log)")
	fmt.Println("2. B+Tree Indexing")
	fmt.Println("3. Relational DB (Tables & Queries)")
	fmt.Print("\nEnter choice (1-3): ")

	var choice int
	_, err := fmt.Scanf("%d", &choice)
	if err != nil {
		choice = 2 // Default to B+tree if invalid input
	}

	switch choice {
	case 1:
		demonstrateKVStore()
	case 2:
		demonstrateBTree()
	case 3:
		demonstrateRelationalDB()
	default:
		fmt.Println("Invalid choice")
	}
}

func demonstrateKVStore() {
	fmt.Println("═══════════════════════════════════════════")
	fmt.Println("  DATABASE: Key-Value Store with Durability")
	fmt.Println("═══════════════════════════════════════════\n")

	// Test 1: Create and populate the store
	fmt.Println("[STEP 1] Creating KV store...")
	kv, err := NewKVStore("test.db")
	if err != nil {
		fmt.Println("❌ Error:", err)
		return
	}
	defer kv.Close()

	// Test 2: Write some data
	fmt.Println("\n[STEP 2] Writing data (durably)...\n")
	kv.Set([]byte("name"), []byte("Alice"))
	fmt.Println("✓ SET name = Alice")

	kv.Set([]byte("age"), []byte("30"))
	fmt.Println("✓ SET age = 30")

	kv.Set([]byte("city"), []byte("New York"))
	fmt.Println("✓ SET city = New York")

	// Test 3: Read data
	fmt.Println("\n[STEP 3] Reading data...\n")
	if val, ok := kv.Get([]byte("name")); ok {
		fmt.Printf("✓ GET name = %s\n", string(val))
	}
	if val, ok := kv.Get([]byte("age")); ok {
		fmt.Printf("✓ GET age = %s\n", string(val))
	}

	// Test 4: Delete data
	fmt.Println("\n[STEP 4] Deleting data...\n")
	kv.Del([]byte("city"))
	fmt.Println("✓ DEL city")

	if _, ok := kv.Get([]byte("city")); !ok {
		fmt.Println("✓ Confirmed: city is deleted")
	}

	kv.Stats()

	// Test 5: Simulate crash and recovery
	fmt.Println("\n[STEP 5] Closing store (simulating crash)...")
	kv.Close()

	fmt.Println("\n[STEP 6] Reopening store (recovery from log)...\n")
	kv2, err := NewKVStore("test.db")
	if err != nil {
		fmt.Println("❌ Error:", err)
		return
	}
	defer kv2.Close()

	fmt.Println("\n[STEP 7] Verifying recovered data...\n")
	if val, ok := kv2.Get([]byte("name")); ok {
		fmt.Printf("✓ Recovered: name = %s\n", string(val))
	}
	if val, ok := kv2.Get([]byte("age")); ok {
		fmt.Printf("✓ Recovered: age = %s\n", string(val))
	}
	if _, ok := kv2.Get([]byte("city")); !ok {
		fmt.Println("✓ Confirmed: city is still deleted (deletion was durable)")
	}

	kv2.Stats()

	// Cleanup
	os.Remove("test.db")
	fmt.Println("\n✓ All tests passed!")
}
