package main

import "fmt"

func main() {
	student := map[string]int{
		"Ali":    85,
		"Ahmed":  90,
		"Hassan": 75,
	}
	fmt.Println(student["Ahmed"])
	student["Hassan"] = 80
	student["Omar"] = 95
	fmt.Println(student)

}
