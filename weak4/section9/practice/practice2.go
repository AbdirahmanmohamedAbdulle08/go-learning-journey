package main

import (
	"fmt"
	"os"
)

func main() {
	data, err := os.ReadFile("message.txt")

	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	fmt.Println("File Content:")
	fmt.Println(string(data))
}
