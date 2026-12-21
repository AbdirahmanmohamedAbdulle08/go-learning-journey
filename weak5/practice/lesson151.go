package main

import (
	"fmt"
	"time"
)

func downloadFile() {
	fmt.Println("[Download] 1. Waxaa bilaabmay soo dejinta faylka...")
	time.Sleep(500 * time.Millisecond)

	fmt.Println("[Download] 2. Faylka waa la soo dejinayaa (50%)...")
	time.Sleep(500 * time.Millisecond)

	fmt.Println("[Download] 3. Soo dejinta faylka way dhammaatay!")
}

func processData() {
	fmt.Println("[Process]  1. Waxaa bilaabmay habaynta xogta...")
	time.Sleep(500 * time.Millisecond)

	fmt.Println("[Process]  2. Xogta waa la falanqeynayaa...")
	time.Sleep(500 * time.Millisecond)

	fmt.Println("[Process]  3. Habaynta xogta way dhammaatay!")
}

func main() {
	go downloadFile()
	go processData()

	time.Sleep(2 * time.Second)
	fmt.Println("Dhammaan shaqooyinkii way dhammaadeen.")
}
