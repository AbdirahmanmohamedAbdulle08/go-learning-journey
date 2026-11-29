package calculator

func Add(a, b int) int {
	result := a + b
	return result
}

func Subs(c, d int) int {

	return c - d
}

// Exporting & Importing Identifiers

func multiply(a, b int) int {
	return a * b
}

//export beacuse start capital and call main page
func Multiply(a, b int) int {
	return multiply(a, b)
}
