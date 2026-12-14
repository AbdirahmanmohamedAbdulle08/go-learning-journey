// Practice 3: Append to a File

package main

import (
	"fmt"
	"os"
)

func main() {
	file, err := os.OpenFile(
		"message.txt",
		os.O_APPEND|os.O_WRONLY,
		0644,
	)

	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}

	defer file.Close()

	_, err = file.WriteString("\nI am practicing Go every day.")

	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}

	fmt.Println("New content added successfully!")
}
