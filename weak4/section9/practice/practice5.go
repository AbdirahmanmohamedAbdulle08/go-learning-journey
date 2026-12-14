// practice 5 check file information
package main

import (
	"fmt"
	"os"
)

func main() {
	info, err := os.Stat("message.txt")

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("File Name:", info.Name())
	fmt.Println("File Size:", info.Size(), "bytes")
	fmt.Println("Is Directory:", info.IsDir())
	fmt.Println("Last Modified:", info.ModTime())
}
