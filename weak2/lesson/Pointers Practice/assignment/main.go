package main

import "fmt"

func Add(a, b int, result *int) {
	*result = a + b
}
func Subtract(a, b int, result *int) {
	*result = a - b
}
func Multiply(a, b int, result *int) {
	*result = a * b
}
func Divide(a, b int, result *int) error {
	if b == 0 {
		return fmt.Errorf("cannot divide by zero")
	}
	*result = a / b
	return nil
}

func main() {
	result := 0
	x := 20
	y := 5
	Add(x, y, &result)
	fmt.Println(result)
	Subtract(x, y, &result)
	fmt.Println(result)
	Multiply(x, y, &result)
	fmt.Println(result)
	Divide(x, y, &result)
	fmt.Println(result)

}
