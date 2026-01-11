package main

import (
	"fmt"
)

func demonstrateBTree() {
	fmt.Println("═══════════════════════════════════════════")
	fmt.Println("  DATABASE: B+Tree Indexing")
	fmt.Println("═══════════════════════════════════════════\n")

	// Create a new B+tree
	fmt.Println("[STEP 1] Creating B+tree...")
	tree := NewBTree()
	fmt.Println("✓ B+tree created (ORDER=4, max 8 keys per node)\n")

	// Insert data
	fmt.Println("[STEP 2] Inserting 10 key-value pairs...")
	data := [][2]string{
		{"alice", "Alice Johnson"},
		{"bob", "Bob Smith"},
		{"charlie", "Charlie Brown"},
		{"diana", "Diana Prince"},
		{"eve", "Eve Wilson"},
		{"frank", "Frank Miller"},
		{"grace", "Grace Lee"},
		{"henry", "Henry Davis"},
		{"iris", "Iris Martinez"},
		{"jack", "Jack Anderson"},
	}

	for _, pair := range data {
		tree.Set([]byte(pair[0]), []byte(pair[1]))
		fmt.Printf("  + SET %s = %s\n", pair[0], pair[1])
	}

	tree.Print()

	// Lookup
	fmt.Println("[STEP 3] Looking up values...")
	lookupKeys := []string{"alice", "charlie", "grace", "notfound"}
	for _, key := range lookupKeys {
		if val, found := tree.Get([]byte(key)); found {
			fmt.Printf("  ✓ GET %s = %s\n", key, string(val))
		} else {
			fmt.Printf("  ✗ GET %s = not found\n", key)
		}
	}

	// Range query
	fmt.Println("\n[STEP 4] Range query (diana to iris)...")
	results := tree.Range([]byte("diana"), []byte("iris"))
	fmt.Printf("  Found %d keys in range:\n", len(results))
	for _, pair := range results {
		fmt.Printf("    - %s = %s\n", string(pair[0]), string(pair[1]))
	}

	// Update
	fmt.Println("\n[STEP 5] Updating existing key...")
	tree.Set([]byte("bob"), []byte("Bob Smith (UPDATED)"))
	if val, _ := tree.Get([]byte("bob")); true {
		fmt.Printf("  ✓ Updated: bob = %s\n", string(val))
	}

	// Delete
	fmt.Println("\n[STEP 6] Deleting keys...")
	deleteKeys := []string{"alice", "diana", "jack"}
	for _, key := range deleteKeys {
		tree.Del([]byte(key))
		fmt.Printf("  - DEL %s\n", key)
	}

	tree.Print()

	// Verify deletions
	fmt.Println("[STEP 7] Verifying deletions...")
	for _, key := range deleteKeys {
		if _, found := tree.Get([]byte(key)); !found {
			fmt.Printf("  ✓ %s is deleted\n", key)
		}
	}

	fmt.Println("\n✓ B+tree demonstration complete!")
	fmt.Println("\n[PROPERTIES]")
	fmt.Println("  • O(log n) lookup time")
	fmt.Println("  • Range queries supported via leaf node links")
	fmt.Println("  • Efficient for disk-based storage")
	fmt.Println("  • Balanced tree structure")
}
