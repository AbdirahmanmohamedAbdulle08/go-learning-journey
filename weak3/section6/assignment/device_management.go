package main

import "fmt"

type Device interface {
	Start()
	Stop()
}

type Phone struct {
	Brand string
}

func (p Phone) Start() {
	fmt.Println(p.Brand, "Phone waa shidmay...")
}

func (p Phone) Stop() {
	fmt.Println(p.Brand, "Phone waa damay.")
}

type Laptop struct {
	Brand string
}

func (l Laptop) Start() {
	fmt.Println(l.Brand, "Laptop waa shidmay...")
}

func (l Laptop) Stop() {
	fmt.Println(l.Brand, "Laptop waa damay.")
}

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
	fmt.Println("file was read:", f.Name)
}

func (f File) Write() {
	fmt.Println("file was written:", f.Name)
}
func DescribeValue(value any) {
	switch v := value.(type) {
	case int:
		fmt.Println("this is  int (int):", v)
	case string:
		fmt.Println("this is  string (string):", v)
	case bool:
		fmt.Println("this is  boolean (bool):", v)
	case float64:
		fmt.Println("this is  float64 (float64):", v)
	default:
		fmt.Printf("unknown type: %v, Type: %T\n", v, v)
	}
}

func PrintValue[T any](value T) {
	fmt.Println("value:", value)
}

func Add[T int | float64](a T, b T) T {
	return a + b
}

func Max[T int | float64](a T, b T) T {
	if a > b {
		return a
	}
	return b
}

func main() {
	fmt.Println("=== 1. Devices ===")
	var d1 Device = Phone{Brand: "Samsung"}
	var d2 Device = Laptop{Brand: "Dell"}
	d1.Start()
	d1.Stop()
	d2.Start()
	d2.Stop()

	fmt.Println("\n=== 2. File ReadWriter ===")
	var rw ReadWriter = File{Name: "assignment.txt"}
	rw.Read()
	rw.Write()

	fmt.Println("\n=== 3. DescribeValue ===")
	DescribeValue(42)
	DescribeValue("Mogadishu")
	DescribeValue(true)
	DescribeValue(3.14)

	fmt.Println("\n=== 4. Generics (PrintValue, Add, Max) ===")
	PrintValue("Hello Go")
	PrintValue(100)
	PrintValue(99.9)

	fmt.Println("Add (int):", Add(10, 20))
	fmt.Println("Add (float64):", Add(5.5, 4.5))

	fmt.Println("Max (int):", Max(15, 25))
	fmt.Println("Max (float64):", Max(12.8, 9.4))
}
