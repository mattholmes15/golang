package main

import "fmt"

type Stack struct {
	items []int
}

// Push 

func (s *Stack) Push(i int){
	s.items = append(s.items, i)
}

// Pop

func (s *Stack) Pop() int {
	removeItem := len(s.items)-1
	removedItem := s.items[removeItem] 
	s.items = s.items[:removeItem]
	return removedItem
}


func main() {
	myStack := Stack{}
	fmt.Println(myStack)
	myStack.Push(100)
	myStack.Push(150)
	fmt.Println(myStack)
	myStack.Pop()
	fmt.Println(myStack)
}

