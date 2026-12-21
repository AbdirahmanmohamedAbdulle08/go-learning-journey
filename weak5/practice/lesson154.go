package main

import "fmt"

func sendMessage(ch chan string) {
	ch <- "Go Channels are powerful"
}

func main() {
	messageChannel := make(chan string)

	go sendMessage(messageChannel)

	msg := <-messageChannel
	fmt.Println(msg)
}
