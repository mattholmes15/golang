package main

import "fmt"

type cat struct {
	name string
	age int
	breed string
}

func initCat() *cat { 
	c := cat{"Jasper", 2, "Mog"}
	fmt.Printf("initCat -> %p\n", &c)
	return &c
}

func main() {
	fmt.Printf("main -> %p\n", initCat())
}





// func main() {
// 	// i, j := 47, 67
// 	// fmt.Println(&i, &j) // Print the address in memory - e.g & is 'address of'

// 	// p := &i
// 	// fmt.Println(*p) // Operator that returns what the pointer is pointing to

// 	a :=4 
// 	squareAdd(&a)
// }


// func squareAdd(p *int) { // *int is just a whole token. We can modify the value a using *p
// 	*p *= *p
// 	fmt.Println(p, *p)
// }