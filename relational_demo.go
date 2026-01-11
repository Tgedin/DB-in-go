package main

import (
	"fmt"
)

func demonstrateRelationalDB() {
	fmt.Println("═══════════════════════════════════════════")
	fmt.Println("  DATABASE: Relational DB with Tables")
	fmt.Println("═══════════════════════════════════════════\n")

	// Create users table
	fmt.Println("[STEP 1] Creating table schema...")
	usersTable := NewTable("users", []Column{
		{Name: "id", Type: INT},
		{Name: "name", Type: STRING},
		{Name: "age", Type: INT},
		{Name: "city", Type: STRING},
	})
	fmt.Println("✓ Created 'users' table with 4 columns (id, name, age, city)")
	usersTable.Stats()

	// Insert data
	fmt.Println("\n[STEP 2] Inserting rows...")
	users := []Row{
		Row{"id": 1, "name": "Alice", "age": 30, "city": "New York"},
		Row{"id": 2, "name": "Bob", "age": 25, "city": "London"},
		Row{"id": 3, "name": "Charlie", "age": 35, "city": "Paris"},
		Row{"id": 4, "name": "Diana", "age": 28, "city": "Tokyo"},
		Row{"id": 5, "name": "Eve", "age": 32, "city": "Berlin"},
	}

	for _, user := range users {
		err := usersTable.Insert(user)
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
		} else {
			fmt.Printf("  + INSERT id=%d, name=%s, age=%d\n", user["id"], user["name"], user["age"])
		}
	}
	fmt.Printf("✓ Inserted %d rows\n", len(users))
	usersTable.Stats()

	// Select all
	fmt.Println("\n[STEP 3] SELECT * (all rows)...")
	allRows := usersTable.Select(nil)
	fmt.Printf("Found %d rows:\n", len(allRows))
	for _, row := range allRows {
		fmt.Printf("  - id=%d, name=%s, age=%d, city=%s\n",
			row["id"], row["name"], row["age"], row["city"])
	}

	// Select with filter (age > 28)
	fmt.Println("\n[STEP 4] SELECT * WHERE age > 28...")
	filtered := usersTable.Select(func(row Row) bool {
		age := row["age"].(int)
		return age > 28
	})
	fmt.Printf("Found %d rows:\n", len(filtered))
	for _, row := range filtered {
		fmt.Printf("  - id=%d, name=%s, age=%d\n",
			row["id"], row["name"], row["age"])
	}

	// Index lookup by name
	fmt.Println("\n[STEP 5] Using index: Get row where name='Bob'...")
	bobRows := usersTable.GetByColumnValue("name", "Bob")
	if len(bobRows) > 0 {
		fmt.Printf("  ✓ Found: id=%d, age=%d, city=%s\n",
			bobRows[0]["id"], bobRows[0]["age"], bobRows[0]["city"])
	} else {
		fmt.Println("  ✗ Not found")
	}

	// Update
	fmt.Println("\n[STEP 6] UPDATE users SET age=31 WHERE name='Alice'...")
	updated, err := usersTable.Update(
		func(row Row) bool { return row["name"].(string) == "Alice" },
		map[string]interface{}{"age": 31},
	)
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
	} else {
		fmt.Printf("✓ Updated %d row(s)\n", updated)
	}

	// Verify update
	aliceRows := usersTable.Select(func(row Row) bool {
		return row["name"].(string) == "Alice"
	})
	if len(aliceRows) > 0 {
		fmt.Printf("  Alice's new age: %d\n", aliceRows[0]["age"])
	}

	// Delete
	fmt.Println("\n[STEP 7] DELETE FROM users WHERE age < 26...")
	deleted, err := usersTable.Delete(
		func(row Row) bool { return row["age"].(int) < 26 },
	)
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
	} else {
		fmt.Printf("✓ Deleted %d row(s)\n", deleted)
	}

	usersTable.Stats()
	fmt.Printf("Remaining rows: %d\n", len(usersTable.Rows))

	// Final state
	fmt.Println("\n[STEP 8] Final table state:")
	for _, row := range usersTable.Rows {
		fmt.Printf("  - id=%d, name=%s, age=%d, city=%s\n",
			row["id"], row["name"], row["age"], row["city"])
	}

	// Multi-column filter
	fmt.Println("\n[STEP 9] Complex query: age >= 30 AND city contains 'New'...")
	complex := usersTable.Select(func(row Row) bool {
		age := row["age"].(int)
		city := row["city"].(string)
		return age >= 30 && (city == "New York")
	})
	fmt.Printf("Found %d rows:\n", len(complex))
	for _, row := range complex {
		fmt.Printf("  - id=%d, name=%s, age=%d, city=%s\n",
			row["id"], row["name"], row["age"], row["city"])
	}

	fmt.Println("\n✓ Relational DB demonstration complete!")
	fmt.Println("\n[CAPABILITIES]")
	fmt.Println("  • Multiple columns with type validation")
	fmt.Println("  • Automatic indexing on all columns")
	fmt.Println("  • Complex WHERE clause filtering")
	fmt.Println("  • INSERT, SELECT, UPDATE, DELETE operations")
	fmt.Println("  • In-memory storage (next: disk persistence)")
}
