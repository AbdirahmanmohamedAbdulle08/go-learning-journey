// practice 4 handles errors in Go. It demonstrates how to create and handle errors using the built-in error interface.
package main

import (
	"fmt"
	"os"
)

func main() {
	data, err := os.ReadFile("unknown.txt")

	if err != nil {
		fmt.Println("File error:", err)
		return
	}

	fmt.Println("File Content:")
	fmt.Println(string(data))
}
