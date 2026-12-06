package main

import "fmt"

func PrintSlice[T any](items []T) {
	for _, item := range items {
		fmt.Printf("Value: %v, Type: %T\n", item, item)
	}
}
func main() {
	intSlice := []int{1, 2, 3, 4, 5}
	stringSlice := []string{"apple", "banana", "cherry"}
	floatSlice := []float64{3.14, 2.71, 1.41}
	PrintSlice(intSlice)
	PrintSlice(stringSlice)
	PrintSlice(floatSlice)
}
