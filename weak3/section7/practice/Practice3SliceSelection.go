package main

import "fmt"

func main() {
	numbers := []int{10, 20, 30, 40, 50, 60}
	fmt.Println(numbers[1:3])
	fmt.Println(numbers[:3])
	fmt.Println(numbers[4:6])

}
