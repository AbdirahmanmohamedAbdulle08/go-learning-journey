package main

import "fmt"

func getmul() func(int) int {
	return func(x int) int {
		return x * 2
	}
}
func main() {
	double := getmul()
	result := double(10)
	fmt.Println(result)
}
