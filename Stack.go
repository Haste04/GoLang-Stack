package main

import "fmt"

// StackNode represents a node in the stack
type StackNode struct {
	data string
	tail *StackNode
}

// StackList represents the stack itself
type StackList struct {
	top   *StackNode
	count int
}

// NewStackList creates and returns a new StackList
func NewStackList() *StackList {
	return &StackList{top: nil, count: 0}
}

// IsEmpty returns true if the stack is empty
func (s *StackList) IsEmpty() bool {
	return s.count == 0
}

// GetCount returns the number of elements in the stack
func (s *StackList) GetCount() int {
	return s.count
}

// Push adds a new element to the top of the stack
func (s *StackList) Push(data string) {
	node := &StackNode{data: data, tail: s.top}
	s.top = node
	s.count++
}

// Pop removes the top element from the stack
// Returns true if successful, false if stack was empty
func (s *StackList) Pop() bool {
	if s.IsEmpty() {
		return false
	}
	s.top = s.top.tail
	s.count--
	return true
}

// Peek returns the top element without removing it
// Returns empty string if stack is empty
func (s *StackList) Peek() string {
	if s.IsEmpty() {
		return ""
	}
	return s.top.data
}

// Display prints the stack elements from top to bottom
func (s *StackList) Display() {
	if s.IsEmpty() {
		fmt.Println("Stack is empty")
		return
	}

	current := s.top
	for current != nil {
		fmt.Println(current.data)
		current = current.tail
	}
}

func main() {
	stack := NewStackList()

	fmt.Println(stack.IsEmpty())
	fmt.Println()

	stack.Push("Bruh")
	stack.Push("Nice")
	stack.Push("Yay")

	fmt.Println(stack.GetCount())
	fmt.Println()

	fmt.Println(stack.IsEmpty())
	fmt.Println()

	stack.Display()
	fmt.Println()

	stack.Pop()
	stack.Display()
	fmt.Println()

	fmt.Println(stack.Peek())
}
