package main

import "fmt"

func sendPrice(ch chan float64) {
	ch <- 25.50
}

func sendQuantity(ch chan int) {
	ch <- 4
}

func main() {
	priceChannel := make(chan float64)
	quantityChannel := make(chan int)

	go sendPrice(priceChannel)
	go sendQuantity(quantityChannel)

	price := <-priceChannel
	quantity := <-quantityChannel

	total := price * float64(quantity)
	fmt.Printf("Total: $%.2f\n", total)
}
