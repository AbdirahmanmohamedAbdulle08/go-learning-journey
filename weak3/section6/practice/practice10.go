package main

import "fmt"

func GetLength[T any](items []T) int {
	return len(items)
}
func main() {
	intSlice := []int{1, 2, 3, 4, 5}
	stringSlice := []string{"apple", "banana", "cherry"}
	floatSlice := []float64{3.14, 2.71, 1.41}
	fmt.Println("Length of intSlice:", GetLength(intSlice))
	fmt.Println("Length of stringSlice:", GetLength(stringSlice))
	fmt.Println("Length of floatSlice:", GetLength(floatSlice))
}
