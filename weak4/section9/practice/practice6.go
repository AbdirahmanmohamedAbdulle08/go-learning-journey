// practice5 delete file
package main

import (
	"fmt"
	"os"
)

func main() {
	err := os.Remove("message.txt")

	if err != nil {
		fmt.Println("Error deleting file:", err)
		return
	}

	fmt.Println("File deleted successfully!")
}
