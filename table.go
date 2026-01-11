package main

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// ColumnType represents the data type of a column
type ColumnType string

const (
	INT    ColumnType = "int"
	STRING ColumnType = "string"
	FLOAT  ColumnType = "float"
)

// Column represents a column definition in a table
type Column struct {
	Name string
	Type ColumnType
}

// Schema defines the structure of a table
type Schema struct {
	Columns []Column
}

// Row represents a single row of data
type Row map[string]interface{}

// Table represents a relational table
type Table struct {
	Name    string
	Schema  Schema
	Rows    []Row // In-memory storage
	Indexes map[string]*BTree // Secondary indexes: column_name → value → rowID
}

// NewTable creates a new table with given name and schema
func NewTable(name string, columns []Column) *Table {
	schema := Schema{Columns: columns}
	return &Table{
		Name:    name,
		Schema:  schema,
		Rows:    []Row{},
		Indexes: make(map[string]*BTree),
	}
}

// validateRow checks if row matches schema and types
func (t *Table) validateRow(row Row) error {
	for _, col := range t.Schema.Columns {
		val, exists := row[col.Name]
		if !exists {
			return fmt.Errorf("missing column: %s", col.Name)
		}

		if !t.validateType(val, col.Type) {
			return fmt.Errorf("type mismatch for %s: expected %s, got %T", col.Name, col.Type, val)
		}
	}
	return nil
}

// validateType checks if value matches expected type
func (t *Table) validateType(val interface{}, typ ColumnType) bool {
	switch typ {
	case INT:
		_, ok := val.(int)
		return ok
	case STRING:
		_, ok := val.(string)
		return ok
	case FLOAT:
		_, ok := val.(float64)
		return ok
	}
	return false
}

// Insert adds a new row to the table and updates indexes
func (t *Table) Insert(row Row) error {
	// Validate schema
	if err := t.validateRow(row); err != nil {
		return err
	}

	// Store row
	rowID := len(t.Rows)
	t.Rows = append(t.Rows, row)

	// Update indexes
	for colName, colVal := range row {
		if _, hasIndex := t.Indexes[colName]; !hasIndex {
			t.Indexes[colName] = NewBTree()
		}

		// Index is column_value → rowID
		key := t.valueToKey(colVal)
		t.Indexes[colName].Set(key, intToBytes(rowID))
	}

	return nil
}

// Select returns rows matching the filter
func (t *Table) Select(filter func(Row) bool) []Row {
	var results []Row

	for _, row := range t.Rows {
		if filter == nil || filter(row) {
			results = append(results, row)
		}
	}

	return results
}

// Update modifies rows matching the filter
func (t *Table) Update(filter func(Row) bool, updates map[string]interface{}) (int, error) {
	count := 0

	for i, row := range t.Rows {
		if filter(row) {
			// Validate update values
			for colName, val := range updates {
				found := false
				for _, col := range t.Schema.Columns {
					if col.Name == colName {
						if !t.validateType(val, col.Type) {
							return 0, fmt.Errorf("type mismatch for %s", colName)
						}
						found = true
						break
					}
				}
				if !found {
					return 0, fmt.Errorf("unknown column: %s", colName)
				}
			}

			// Remove old index entries
			for colName, oldVal := range row {
				if _, hasIndex := t.Indexes[colName]; hasIndex {
					key := t.valueToKey(oldVal)
					t.Indexes[colName].Del(key)
				}
			}

			// Update row
			for colName, newVal := range updates {
				row[colName] = newVal
			}
			t.Rows[i] = row

			// Add new index entries
			for colName, newVal := range updates {
				if _, hasIndex := t.Indexes[colName]; hasIndex {
					key := t.valueToKey(newVal)
					t.Indexes[colName].Set(key, intToBytes(i))
				}
			}

			count++
		}
	}

	return count, nil
}

// Delete removes rows matching the filter
func (t *Table) Delete(filter func(Row) bool) (int, error) {
	count := 0
	newRows := []Row{}

	for _, row := range t.Rows {
		if filter(row) {
			// Remove index entries
			for colName, val := range row {
				if _, hasIndex := t.Indexes[colName]; hasIndex {
					key := t.valueToKey(val)
					t.Indexes[colName].Del(key)
				}
			}
			count++
		} else {
			newRows = append(newRows, row)
		}
	}

	t.Rows = newRows
	return count, nil
}

// GetRowByID retrieves a row by its ID
func (t *Table) GetRowByID(id int) (Row, bool) {
	if id >= 0 && id < len(t.Rows) {
		return t.Rows[id], true
	}
	return nil, false
}

// GetByColumnValue uses index to find rows (simple version)
func (t *Table) GetByColumnValue(colName string, value interface{}) []Row {
	var results []Row

	if index, hasIndex := t.Indexes[colName]; hasIndex {
		key := t.valueToKey(value)
		if val, found := index.Get(key); found {
			rowID := bytesToInt(val)
			if row, ok := t.GetRowByID(rowID); ok {
				results = append(results, row)
			}
		}
	}

	return results
}

// valueToKey converts a value to bytes for indexing
func (t *Table) valueToKey(val interface{}) []byte {
	switch v := val.(type) {
	case int:
		return intToBytes(v)
	case string:
		return []byte(v)
	case float64:
		return []byte(fmt.Sprintf("%f", v))
	}
	return nil
}

// Helper functions for byte conversion
func intToBytes(val int) []byte {
	return []byte(strconv.Itoa(val))
}

func bytesToInt(b []byte) int {
	val, _ := strconv.Atoi(string(b))
	return val
}

// String returns a string representation of the table
func (t *Table) String() string {
	data, _ := json.MarshalIndent(t.Rows, "", "  ")
	return fmt.Sprintf("Table: %s\n%s", t.Name, string(data))
}

// Stats prints table statistics
func (t *Table) Stats() {
	fmt.Printf("\n[TABLE: %s]\n", t.Name)
	fmt.Printf("  Rows: %d\n", len(t.Rows))
	fmt.Printf("  Columns: ")
	for i, col := range t.Schema.Columns {
		if i > 0 {
			fmt.Printf(", ")
		}
		fmt.Printf("%s(%s)", col.Name, col.Type)
	}
	fmt.Printf("\n")
	fmt.Printf("  Indexes: ")
	for name := range t.Indexes {
		fmt.Printf("%s ", name)
	}
	fmt.Printf("\n")
}
