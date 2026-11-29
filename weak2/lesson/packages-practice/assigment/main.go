package main

import (
	"assigment/order"
	"fmt"
)

func main() {
	total := order.CalculateTotal(25, 4)
	fmt.Println(total)
	invalidTotal := order.CalculateTotal(0, 4)
	fmt.Println(invalidTotal)
}
