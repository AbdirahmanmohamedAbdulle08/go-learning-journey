package main

import "fmt"

type Device interface {
	Start()
}

type Phone struct{}

func (p Phone) Start() {
	fmt.Println("Phone is starting...")
}

type Laptop struct{}

func (l Laptop) Start() {
	fmt.Println("Laptop is starting...")
}
func TurnOn(d Device) {
	d.Start()
}
func main() {
	myPhone := Phone{}
	myLaptop := Laptop{}

	TurnOn(myPhone)
	TurnOn(myLaptop)
}
