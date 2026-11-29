package main

import (
	"fmt"
	"task5/calculator"
)

func main() {
	add := calculator.Add(5, 7)
	sub := calculator.Sub(5, 2)
	mul := calculator.Mul(4, 3)
	fmt.Println("your sum numbers are:", add, "\nyour sub numbers are:", sub, "\nyour multi number is:", mul)
}
