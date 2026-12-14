package main

import "fmt"

func sum(num ...int) {
	total := 0
	for _, value := range num {
		total += value
	}
	fmt.Println(total)
}
func main() {
	price := []int{100, 200, 300}
	sum(price...)
}
