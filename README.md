# Database From Scratch

A personal learning project building a relational database from scratch in Go.

Following: [Build Your Own Database](https://build-your-own.org/database/)

## ✅ Completed Features

- **Durability & Atomicity** - Append-only log with fsync, crash recovery, checksums
- **Indexing Data Structures** - B+tree implementation with O(log n) lookups and range queries
- **Relational Database** - Tables with schemas, automatic indexing, type validation
- **CRUD Operations** - INSERT, SELECT, UPDATE, DELETE with filtering

## 📚 Project Structure

### Architecture Diagram

```mermaid
graph TB
    subgraph "Application"
        App["User Query<br/>INSERT/SELECT/UPDATE/DELETE"]
    end

    subgraph "Layer 3: Relational DB"
        Table["Table Manager<br/>Schema validation<br/>Type checking<br/>CRUD operations"]
    end

    subgraph "Layer 2: Indexing"
        BTree["B+Tree Index<br/>O(log n) lookups<br/>Range queries<br/>Automatic rebalancing"]
    end

    subgraph "Layer 1: Durability"
        KV["Key-Value Store<br/>Append-only log<br/>fsync durability<br/>Crash recovery"]
    end

    subgraph "Persistence"
        Disk["Disk Storage<br/>Log file<br/>Data file"]
    end

    App -->|queries| Table
    Table -->|indexes rows| BTree
    BTree -->|key-value pairs| KV
    KV -->|writes| Disk

    style App fill:#e1f5ff
    style Table fill:#ffe1e1
    style BTree fill:#e1ffe1
    style KV fill:#fff3e0
    style Disk fill:#f0f0f0
```

### Layer 1: Key-Value Store (`kv.go`)

- Append-only log for durability
- CRC32 checksums for crash detection
- `fsync()` for persistence guarantees
- In-memory recovery from log on startup
- 150 lines of code

### Layer 2: B+Tree Indexing (`btree.go`)

- Self-balancing tree structure
- Efficient disk-friendly node design
- Range queries via linked leaf nodes
- Get/Set/Del operations in O(log n)
- 280 lines of code

### Layer 3: Relational Database (`table.go`)

- Multi-column tables with schemas
- Type validation (int, string, float)
- Automatic indexing on all columns
- Complex WHERE clause filtering
- 230 lines of code

## 🚀 Usage

Run the interactive demo:

```bash
cd "DB in go"
go run main.go kv.go btree.go btree_demo.go table.go relational_demo.go
```

Choose demo:

1. **KV Store** - See durability & recovery in action
2. **B+Tree** - Explore indexing and range queries
3. **Relational DB** - Full table operations with SQL-like queries

## 💡 Key Learning Points

### Durability Challenge

```
Problem: How to save data safely without corruption?

Solution:
1. Never update in-place (causes half-writes)
2. Write to temporary location
3. Fsync to guarantee on disk
4. Atomic rename to switch
5. Validate checksums on recovery
```

### Indexing Efficiency

```
Linear scan: O(n) - Check every row
B+tree index: O(log n) - Navigate tree structure

Example with 1 million rows:
- Scan: 1,000,000 comparisons
- B+tree: ~20 comparisons
```

### Table Design

```
Tables map to B+tree indexes:
┌─ Column 1 (id) → B+tree index
├─ Column 2 (name) → B+tree index
├─ Column 3 (age) → B+tree index
└─ Column 4 (city) → B+tree index

Each row automatically indexed on all columns
```

## 📊 Code Statistics

- **kv.go** - 150 lines (Key-value store with durability)
- **btree.go** - 280 lines (B+tree implementation)
- **table.go** - 230 lines (Relational table layer)
- **main.go** - 100 lines (Demo interface)
- **Total** - ~760 lines of core database logic

## 🎯 What This Project Teaches

✅ Crash recovery & atomic writes  
✅ Self-balancing data structures  
✅ Schema validation & type checking  
✅ Index-based query optimization  
✅ Layered architecture design

## 🚫 Out of Scope (Production Features)

Not implemented (would add 1000s more lines):

- SQL parser & query planner
- Transactions & ACID guarantees
- Concurrency control & locking
- Disk page management
- Query optimization
- Replication & failover
- Permissions & security

## 🏗️ Architecture Layers

```
┌─────────────────────────────────────────────┐
│  Layer 3: Relational DB                     │
│  - Tables with schemas                      │
│  - INSERT/SELECT/UPDATE/DELETE              │
│  - Multiple indexes per table               │
└─────────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────────┐
│  Layer 2: B+Tree Indexing                   │
│  - O(log n) lookups                         │
│  - Range queries                            │
│  - Balanced tree operations                 │
└─────────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────────┐
│  Layer 1: Durable KV Store                  │
│  - Append-only log                          │
│  - fsync() for durability                   │
│  - Crash recovery                           │
└─────────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────────┐
│  OS: Disk & Filesystem                      │
└─────────────────────────────────────────────┘
```

## 📚 How Databases Work

This project covers the **foundation** that every database shares:

1. **Durability** - Data survives crashes (fsync + logging)
2. **Indexing** - Fast lookups (B+trees, hash tables)
3. **Schema** - Type safety and structure validation
4. **Recovery** - Replay logs on startup to rebuild state

Production databases add:

- SQL parser for user queries
- Transaction support for multi-step atomicity
- Concurrency control for parallel access
- Query optimization for speed
- Replication for fault tolerance
