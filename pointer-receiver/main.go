package main

import "fmt"

type Counter struct {
	Number int
}

func (c *Counter) IncrementPointer() {
	c.Number++
}

func (c Counter) Increment() {
	c.Number++
}

func (c *Counter) Sqr() {
	c.Number *= c.Number
}

func main() {
	c := Counter{Number: 4}
	c.Increment()

	d := Counter{Number: 4}

	d.IncrementPointer()
	d.Sqr()

	fmt.Println("Value:", c.Number) // Doesen't Increment, no overwriting
	fmt.Println("Value:", d.Number) // Does increment as there is a pointer
}