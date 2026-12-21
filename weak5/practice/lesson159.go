package main

import "fmt"

func processOrder() {
	defer fmt.Println("1. Order processing finished")
	defer fmt.Println("2. Closing database connection...")
	defer fmt.Println("3. Cleaning up temporary files...")

	fmt.Println("Checking order...")
	fmt.Println("Processing payment...")
	fmt.Println("Preparing delivery...")
}

func main() {
	processOrder()
}
