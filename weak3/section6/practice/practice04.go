package main

import "fmt"

func CheckType(value any) {
	switch v := value.(type) {
	case int:
		fmt.Printf("Value: %d, Type: int\n", v)
	case string:
		fmt.Printf("Value: %s, Type: string\n", v)
	case bool:
		fmt.Printf("Value: %t, Type: bool\n", v)
	case float64:
		fmt.Printf("Value: %f, Type: float64\n", v)
	default:
		fmt.Printf("Value: %v, Type: %T\n", v, v)
	}
}
func main() {
	printany(25)
	printany("golang")
	printany(3.14)
	printany(true)
}
