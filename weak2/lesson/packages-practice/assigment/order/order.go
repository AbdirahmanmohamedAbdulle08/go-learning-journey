package order

func isValid(price, quantity int) bool {
	return price > 0 && quantity > 0
}
func CalculateTotal(price, quantity int) int {
	if !isValid(price, quantity) {
		return 0
	}
	return price * quantity
}
