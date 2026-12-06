package main

import "fmt"

func main() {
	slice := []int{80, 90, 75, 95}
	slice = append(slice, 88)
	fmt.Println("First Score:", slice[0])
	fmt.Println("Length:", len(slice))
	fmt.Println("All Scores:", slice)
}
