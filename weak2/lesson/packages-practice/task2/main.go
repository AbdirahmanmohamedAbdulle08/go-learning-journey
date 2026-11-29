// Multiple Packages
package main

import (
	"fmt"
	"task2/calculator"
)

func main() {
	add := calculator.Add(5, 6)
	fmt.Println(add)
	sub := calculator.Subs(15, 7)
	fmt.Println(sub)
	multiply := calculator.Multiply(4, 3)
	fmt.Println(multiply)
	// mult := calculator.multiply(2, 4)
	// fmt.Println(mult)
}
