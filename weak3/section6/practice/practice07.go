package main

import "fmt"

func Add[T int | float64](a T, b T) T {
	return a + b
}
func main() {
	intResult := Add(5, 10)
	floatResult := Add(3.14, 2.71)
	fmt.Println("Integer Result:", intResult)
	fmt.Println("Float Result:", floatResult)

}
