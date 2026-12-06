package main

import "fmt"

type Reader interface {
	Read()
}
type Writer interface {
	Write()
}
type ReadWriter interface {
	Reader
	Writer
}
type File struct {
	Name string
}

func (f File) Read() {
	fmt.Println("Reading from file:", f.Name)
}
func (f File) Write() {
	fmt.Println("Writing to file:", f.Name)
}
func Process(f ReadWriter) {
	f.Read()
	f.Write()
}

func main() {
	myFile := File{Name: "data.txt"}
	Process(myFile)
}
