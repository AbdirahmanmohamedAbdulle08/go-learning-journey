package main

import "fmt"

func main() {
	students := map[string]int{
		"Ali":    85,
		"Ahmed":  90,
		"Hassan": 80,
		"Omar":   95,
	}
	for name, marks := range students {
		fmt.Println(name, marks)
	}
	total := 0
	for _, marks := range students {
		total += marks
	}
	fmt.Println("Total marks:", total)
	avarage := float64(total) / float64(len(students))
	fmt.Println("Average marks:", avarage)
}
