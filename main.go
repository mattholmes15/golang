package main

import (
	"fmt"
)

func add(x, y int) int {
	return x + y
}

func swap(x, y string) (string, string) {
	return y, x
}

func split(sum int) (x, y int) {
	x = sum * 4
	y = sum - x
	return
}

// Variables

var python bool

func main() {
	fmt.Println(add(2, 2))
	fmt.Println(swap("hello", "egg"))
	fmt.Println(split(20))
	fmt.Println(python)
}
