package main

import "fmt"

type cat struct {
	prices map[string]float64
}

func newCat() cat {
	c := cat{
		prices: map[string]float64{"Jasper": 5.50, "Opal": 23.60},
	}
	return c
}

// Limit the function to cat objects
func (c cat) format() string { // Reciever function
	fs := "Hello, the prices are as follows: \n"
	var total float64 = 0

	for k, v := range c.prices {
		fs += fmt.Sprintf("%v ... £%0.2f \n", k+":", v)
		total += v
	}

	fs += fmt.Sprintf("%v ... $%0.2f", "total:" , total)
	return fs
}



func main() {
	cat := newCat()
	fmt.Println(cat.format())
}