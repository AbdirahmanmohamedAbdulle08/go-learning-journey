package main

import (
	"fmt"
	"time"
)

func printNumbers() {
	for i := 1; i <= 5; i++ {
		fmt.Println("Number:", i)
		time.Sleep(200 * time.Millisecond)
	}
}

func printLetters() {
	for ch := 'A'; ch <= 'E'; ch++ {
		fmt.Printf("Letter: %c\n", ch)
		time.Sleep(200 * time.Millisecond)
	}
}

func main() {
	go printNumbers()
	go printLetters()

	time.Sleep(2 * time.Second)
	fmt.Println("Shaqadii way dhammaatay!")
}
