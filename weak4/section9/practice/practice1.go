package main

import (
	"fmt"
	"os"
)

func main() {
	data := []byte("Welcome to Go File Handling!")

	err := os.WriteFile("message.txt", data, 0644)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("File created successfully!")
}
