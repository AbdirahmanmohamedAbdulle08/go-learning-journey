package main

import "fmt"

func main() {
	var score [5]int
	score[0] = 85
	score[1] = 90
	score[2] = 75
	score[3] = 88
	score[4] = 95
	fmt.Println(score[0])
	score[1] = 92
	fmt.Println(len(score))
	fmt.Println(score)
}
