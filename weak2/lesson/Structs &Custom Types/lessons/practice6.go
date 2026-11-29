package main

import "fmt"

type Score int

func (s Score) IsPassed() bool {
	return s >= 50
}

func main() {
	var s1 Score = 75
	var s2 Score = 40
	fmt.Printf("Score %d passed: %v\n", s1, s1.IsPassed())
	fmt.Printf("Score %d passed: %v\n", s2, s2.IsPassed())
}
