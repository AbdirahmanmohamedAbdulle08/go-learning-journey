package main

import (
	"fmt"
	"time"
)

func welcomeUser(name string) {
	fmt.Println("Kusoo dhawow:", name)
}

func calculateTotal(price float64, quantity int) {
	total := price * float64(quantity)
	fmt.Printf("Wadarta guud: %.2f\n", total)
}

func main() {
	go welcomeUser("Abdirahman")
	go calculateTotal(12.50, 4)

	time.Sleep(1 * time.Second)
}
