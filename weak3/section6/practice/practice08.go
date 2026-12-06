package main

import "fmt"

func Max[T int | float64](a T, b T) T {
	if a > b {
		return a
	}
	return b
}
func main() {
	intResult := Max(10, 20)
	floatResult := Max(3.14, 2.71)
	fmt.Println("Max Integer:", intResult)
	fmt.Println("Max Float:", floatResult)
}
