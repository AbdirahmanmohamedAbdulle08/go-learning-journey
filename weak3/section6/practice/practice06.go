package main

import "fmt"

func PrintValue[T any](value T) {
	fmt.Printf("Value: %v, Type: %T\n", value, value)
}

func main() {
	PrintValue(25)
	PrintValue("golang")
	PrintValue(3.14)
	PrintValue([]int{1, 2, 3})
	PrintValue(true)
}
