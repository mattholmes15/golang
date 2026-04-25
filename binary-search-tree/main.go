package main

import "fmt"

// Node
type Node struct {
	Key int
	Left *Node
	Right *Node
}

var nodeCount int

// Insert
func (n *Node) Insert(k int){
	if n.Key < k {
		// Move right
		if n.Right == nil{
			n.Right = &Node{Key: k}
		} else {
			n.Right.Insert(k) // Recursive call onto the right child - so, if empty, do it again, go down the tree
		}
	} else if n.Key > k {
		// Move left
		if n.Left == nil {
			n.Left = &Node{Key: k}
		} else {
			n.Left.Insert(k)
		}
	}
}

// Search
func (n *Node) Search(k int) bool {

	nodeCount++

	if n == nil { // End of the tree, no match
		return false
	}
	if n.Key < k {
		// move right
		n.Right.Search(k)
	} else if n.Key > k {
		return n.Left.Search(k)
	}
	return true
}


func main(){
	tree := &Node{Key: 100}
	fmt.Println(tree)
	tree.Insert(50) // Pointer
	tree.Insert(200)
	tree.Insert(21)
	tree.Insert(44)
	fmt.Println(tree.Search(21))
	fmt.Println(tree)
	fmt.Println(nodeCount)
}