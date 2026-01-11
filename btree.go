package main

import (
	"bytes"
	"fmt"
)

// BNode represents a node in the B+tree
type BNode struct {
	isLeaf bool        // True if leaf node
	keys   [][]byte    // Keys stored in this node
	vals   [][]byte    // Values (only for leaf nodes)
	kids   []*BNode    // Child pointers (only for internal nodes)
	next   *BNode      // Next sibling (for range queries on leaves)
}

// BTree is a B+tree index structure
type BTree struct {
	root *BNode
}

const ORDER = 3 // Max children per node

// NewBTree creates a new empty B+tree
func NewBTree() *BTree {
	return &BTree{
		root: &BNode{isLeaf: true},
	}
}

// Get searches for a key
func (bt *BTree) Get(key []byte) ([]byte, bool) {
	return bt.get(bt.root, key)
}

func (bt *BTree) get(node *BNode, key []byte) ([]byte, bool) {
	i := 0
	for i < len(node.keys) && bytes.Compare(key, node.keys[i]) > 0 {
		i++
	}

	if i < len(node.keys) && bytes.Equal(key, node.keys[i]) {
		if node.isLeaf {
			return node.vals[i], true
		}
		// For internal nodes, continue search in child
		return bt.get(node.kids[i+1], key)
	}

	if node.isLeaf {
		return nil, false
	}

	return bt.get(node.kids[i], key)
}

// Set inserts or updates a key-value pair
func (bt *BTree) Set(key, val []byte) {
	root := bt.root

	// If root is full, split it
	if len(root.keys) >= 2*ORDER-1 {
		newRoot := &BNode{isLeaf: false}
		newRoot.kids = []*BNode{root}
		bt.splitChild(newRoot, 0)
		bt.root = newRoot
	}

	bt.insertNonFull(bt.root, key, val)
}

func (bt *BTree) insertNonFull(node *BNode, key, val []byte) {
	i := len(node.keys) - 1

	if node.isLeaf {
		// Insert directly into leaf
		node.keys = append(node.keys, nil)
		node.vals = append(node.vals, nil)

		for i >= 0 && bytes.Compare(key, node.keys[i]) < 0 {
			node.keys[i+1] = node.keys[i]
			node.vals[i+1] = node.vals[i]
			i--
		}

		node.keys[i+1] = key
		node.vals[i+1] = val
	} else {
		// Find child to insert into
		for i >= 0 && bytes.Compare(key, node.keys[i]) < 0 {
			i--
		}
		i++

		// Check if child is full
		if len(node.kids[i].keys) >= 2*ORDER-1 {
			bt.splitChild(node, i)
			if bytes.Compare(key, node.keys[i]) > 0 {
				i++
			}
		}

		bt.insertNonFull(node.kids[i], key, val)
	}
}

func (bt *BTree) splitChild(parent *BNode, i int) {
	full := parent.kids[i]
	mid := ORDER - 1
	split := &BNode{
		isLeaf: full.isLeaf,
		keys:   append([][]byte{}, full.keys[mid+1:]...),
	}

	if full.isLeaf {
		split.vals = append([][]byte{}, full.vals[mid+1:]...)
		split.next = full.next
		full.next = split
	} else {
		split.kids = append([]*BNode{}, full.kids[mid+1:]...)
	}

	parent.keys = append(parent.keys[:i], append([][]byte{full.keys[mid]}, parent.keys[i:]...)...)
	parent.kids = append(parent.kids[:i+1], append([]*BNode{split}, parent.kids[i+1:]...)...)

	full.keys = full.keys[:mid]
	if full.isLeaf {
		full.vals = full.vals[:mid]
	} else {
		full.kids = full.kids[:mid+1]
	}
}

// Del removes a key from the tree
func (bt *BTree) Del(key []byte) {
	bt.delete(bt.root, key)

	// If root is empty, make its only child the new root
	if len(bt.root.keys) == 0 && !bt.root.isLeaf && len(bt.root.kids) > 0 {
		bt.root = bt.root.kids[0]
	}
}

func (bt *BTree) delete(node *BNode, key []byte) {
	i := 0
	for i < len(node.keys) && bytes.Compare(key, node.keys[i]) > 0 {
		i++
	}

	if node.isLeaf {
		if i < len(node.keys) && bytes.Equal(key, node.keys[i]) {
			node.keys = append(node.keys[:i], node.keys[i+1:]...)
			node.vals = append(node.vals[:i], node.vals[i+1:]...)
		}
		return
	}

	if i < len(node.keys) && bytes.Equal(key, node.keys[i]) {
		// Key exists in internal node - merge children and recurse
		if len(node.kids[i].keys) >= ORDER {
			// Get predecessor
			bt.delete(node.kids[i], key)
		} else if len(node.kids[i+1].keys) >= ORDER {
			// Get successor
			bt.delete(node.kids[i+1], key)
		} else {
			// Merge and delete from merged node
			bt.merge(node, i)
			bt.delete(node.kids[i], key)
		}
	} else {
		// Key should be in child
		if len(node.kids[i].keys) < ORDER {
			// Fill child if it's minimal
			bt.fill(node, i)
		}

		if i < len(node.keys) && bytes.Compare(key, node.keys[i]) > 0 {
			i++
		}

		if i < len(node.kids) {
			bt.delete(node.kids[i], key)
		}
	}
}

func (bt *BTree) fill(node *BNode, i int) {
	// If previous sibling has at least ORDER keys, borrow
	if i > 0 && len(node.kids[i-1].keys) >= ORDER {
		bt.borrowFromPrev(node, i)
		return
	}

	// If next sibling has at least ORDER keys, borrow
	if i < len(node.kids)-1 && len(node.kids[i+1].keys) >= ORDER {
		bt.borrowFromNext(node, i)
		return
	}

	// Merge with sibling
	if i < len(node.kids)-1 {
		bt.merge(node, i)
	} else {
		bt.merge(node, i-1)
	}
}

func (bt *BTree) borrowFromPrev(node *BNode, child int) {
	ci := node.kids[child]
	si := node.kids[child-1]

	ci.keys = append([][]byte{node.keys[child-1]}, ci.keys...)

	if ci.isLeaf {
		ci.vals = append([][]byte{si.vals[len(si.vals)-1]}, ci.vals...)
	} else {
		ci.kids = append([]*BNode{si.kids[len(si.kids)-1]}, ci.kids...)
	}

	node.keys[child-1] = si.keys[len(si.keys)-1]
	si.keys = si.keys[:len(si.keys)-1]

	if !si.isLeaf {
		si.kids = si.kids[:len(si.kids)-1]
	} else {
		si.vals = si.vals[:len(si.vals)-1]
	}
}

func (bt *BTree) borrowFromNext(node *BNode, child int) {
	ci := node.kids[child]
	si := node.kids[child+1]

	ci.keys = append(ci.keys, node.keys[child])

	if ci.isLeaf {
		ci.vals = append(ci.vals, si.vals[0])
	} else {
		ci.kids = append(ci.kids, si.kids[0])
	}

	node.keys[child] = si.keys[0]
	si.keys = si.keys[1:]

	if !si.isLeaf {
		si.kids = si.kids[1:]
	} else {
		si.vals = si.vals[1:]
	}
}

func (bt *BTree) merge(node *BNode, i int) {
	ci := node.kids[i]
	si := node.kids[i+1]

	ci.keys = append(ci.keys, node.keys[i])
	ci.keys = append(ci.keys, si.keys...)

	if ci.isLeaf {
		ci.vals = append(ci.vals, si.vals...)
		ci.next = si.next
	} else {
		ci.kids = append(ci.kids, si.kids...)
	}

	node.keys = append(node.keys[:i], node.keys[i+1:]...)
	node.kids = append(node.kids[:i+1], node.kids[i+2:]...)
}

// Range returns all key-value pairs where start <= key <= end
func (bt *BTree) Range(start, end []byte) [][2][]byte {
	var results [][2][]byte
	bt.rangeSearch(bt.root, start, end, &results)
	return results
}

func (bt *BTree) rangeSearch(node *BNode, start, end []byte, results *[][2][]byte) {
	i := 0

	for i < len(node.keys) && bytes.Compare(start, node.keys[i]) > 0 {
		i++
	}

	for i < len(node.keys) && bytes.Compare(node.keys[i], end) <= 0 {
		if !node.isLeaf {
			bt.rangeSearch(node.kids[i], start, end, results)
		}

		if bytes.Compare(node.keys[i], start) >= 0 && bytes.Compare(node.keys[i], end) <= 0 {
			if node.isLeaf {
				*results = append(*results, [2][]byte{node.keys[i], node.vals[i]})
			}
		}

		i++
	}

	if !node.isLeaf && i < len(node.kids) {
		bt.rangeSearch(node.kids[i], start, end, results)
	}
}

// Print outputs tree structure for debugging
func (bt *BTree) Print() {
	fmt.Println("\n[B+TREE] Structure:")
	bt.printNode(bt.root, 0)
	fmt.Println()
}

func (bt *BTree) printNode(node *BNode, depth int) {
	indent := ""
	for i := 0; i < depth; i++ {
		indent += "  "
	}

	nodeType := "LEAF"
	if !node.isLeaf {
		nodeType = "INTERNAL"
	}

	fmt.Printf("%s[%s] keys: ", indent, nodeType)
	for _, k := range node.keys {
		fmt.Printf("%s ", string(k))
	}
	fmt.Println()

	if !node.isLeaf {
		for _, child := range node.kids {
			bt.printNode(child, depth+1)
		}
	}
}
