// price calculator
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

type CalculationStrategy func(float64, int) float64

type ReceiptItem struct {
	Name       string
	Quantity   int
	UnitPrice  float64
	FinalPrice float64
	BonusItems int
}

func calculateBasePrice(unitPrice float64, quantity int) float64 {
	return unitPrice * float64(quantity)
}

func sumAllItems(totals ...float64) float64 {
	var grandTotal float64
	for _, total := range totals {
		grandTotal += total
	}
	return grandTotal
}

func createDiscountTracker(discountRate float64) func(float64) (float64, float64) {
	totalSaved := 0.0
	return func(amount float64) (float64, float64) {
		discount := amount * discountRate
		totalSaved += discount
		return amount - discount, totalSaved
	}
}

func calculateBulkBonusItems(purchasedQty int, threshold int) int {
	if purchasedQty < threshold {
		return 0
	}
	return 1 + calculateBulkBonusItems(purchasedQty-threshold, threshold)
}

func applyPromoCode(code string) (float64, string) {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "SAVE10":
		return 0.10, "10%"
	case "SAVE20":
		return 0.20, "20%"
	default:
		return 0.0, "Ma jiro koodh qiimo dhimis ah"
	}
}

func readInput(reader *bufio.Reader, prompt string) (string, error) {
	fmt.Print(prompt)
	input, err := reader.ReadString('\n')
	if err != nil {
		if errors.Is(err, io.EOF) {
			trimmed := strings.TrimSpace(input)
			if len(trimmed) > 0 {
				return trimmed, nil
			}
			return "", fmt.Errorf("gelinta xogta waa la xiray: %w", io.EOF)
		}
		return "", fmt.Errorf("cilad ayaa ka dhacday akhrinta xogta: %w", err)
	}
	return strings.TrimSpace(input), nil
}

func readNonEmptyString(reader *bufio.Reader, prompt string) (string, error) {
	input, err := readInput(reader, prompt)
	if err != nil {
		return "", err
	}
	if len(input) == 0 {
		return "", errors.New("magaca shaygu ma bannaanaan karo")
	}
	return input, nil
}

func readInt(reader *bufio.Reader, prompt string) (int, error) {
	input, err := readInput(reader, prompt)
	if err != nil {
		return 0, err
	}
	val, err := strconv.Atoi(input)
	if err != nil {
		return 0, errors.New("fadlan geli tiro sax ah (integer)")
	}
	if val <= 0 {
		return 0, errors.New("tiradu waa inay ka weynaataa 0")
	}
	return val, nil
}

func readFloat(reader *bufio.Reader, prompt string) (float64, error) {
	input, err := readInput(reader, prompt)
	if err != nil {
		return 0, err
	}
	val, err := strconv.ParseFloat(input, 64)
	if err != nil {
		return 0, errors.New("fadlan geli qiimo sax ah (tusaale: 19.99)")
	}
	if math.IsNaN(val) || math.IsInf(val, 0) || val <= 0 {
		return 0, errors.New("qiimuhu waa inuu noqdaa tiro sax ah oo ka weyn 0")
	}
	return val, nil
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("========================================")
	fmt.Println("       XISAABIYAHA QIIMAHA ALAABTA      ")
	fmt.Println("========================================")

	itemCount, err := readInt(reader, "Imisa nooc oo alaab ah ayaad rabtaa inaad xisaabiso? ")
	if err != nil {
		fmt.Println("[Cilad]:", err)
		return
	}

	promoInput, err := readInput(reader, "Geli koodhka qiimo dhimista (SAVE10, SAVE20, ama riix Enter si aad u dhaafto): ")
	if err != nil {
		fmt.Println("[Cilad]:", err)
		return
	}

	discountRate, promoMessage := applyPromoCode(promoInput)
	applyDiscount := createDiscountTracker(discountRate)

	var strategy CalculationStrategy = calculateBasePrice
	var itemTotals []float64
	var receiptItems []ReceiptItem
	var totalBonusItems int

	formatCurrency := func(amount float64) string {
		return fmt.Sprintf("$%.2f", amount)
	}

	for i := 1; i <= itemCount; i++ {
		fmt.Printf("\n--- Alaabta %d ---\n", i)

		name, err := readNonEmptyString(reader, "Geli magaca shayga: ")
		if err != nil {
			fmt.Println("[Cilad]:", err)
			i--
			continue
		}

		price, err := readFloat(reader, "Geli qiimaha halka shay: ")
		if err != nil {
			fmt.Println("[Cilad]:", err)
			i--
			continue
		}

		qty, err := readInt(reader, "Geli tirada alaabta: ")
		if err != nil {
			fmt.Println("[Cilad]:", err)
			i--
			continue
		}

		rawTotal := strategy(price, qty)
		discountedTotal, cumulativeSavings := applyDiscount(rawTotal)
		bonusItems := calculateBulkBonusItems(qty, 5)

		itemTotals = append(itemTotals, discountedTotal)
		totalBonusItems += bonusItems
		receiptItems = append(receiptItems, ReceiptItem{
			Name:       name,
			Quantity:   qty,
			UnitPrice:  price,
			FinalPrice: discountedTotal,
			BonusItems: bonusItems,
		})

		fmt.Printf("[✓] %s: %s | Dhimis Kadib: %s | Hadiyad: %d | Badbaaday: %s\n",
			name,
			formatCurrency(rawTotal),
			formatCurrency(discountedTotal),
			bonusItems,
			formatCurrency(cumulativeSavings),
		)
	}

	subtotalAfterDiscount := sumAllItems(itemTotals...)
	taxAmount := subtotalAfterDiscount * 0.05
	finalPayable := subtotalAfterDiscount + taxAmount

	fmt.Println("\n========================================")
	fmt.Println("           RASIIDKA UGU DAMBEEYA        ")
	fmt.Println("========================================")
	for idx, item := range receiptItems {
		fmt.Printf("%d. %-15s (%d x %s) -> %s\n",
			idx+1,
			item.Name,
			item.Quantity,
			formatCurrency(item.UnitPrice),
			formatCurrency(item.FinalPrice),
		)
	}
	fmt.Println("----------------------------------------")
	fmt.Printf("Xaaladda Qiimo Dhimista:          %s\n", promoMessage)
	fmt.Printf("Wadarta Noocyada Alaabta:         %d\n", itemCount)
	fmt.Printf("Hadiyadaha Bilaashka ah:          %d\n", totalBonusItems)
	fmt.Printf("Wadarta Guud (Canshuur La'aan):   %s\n", formatCurrency(subtotalAfterDiscount))
	fmt.Printf("Canshuurta (5%%):                  %s\n", formatCurrency(taxAmount))
	fmt.Printf("Lacagta Guud ee La Bixinayo:      %s\n", formatCurrency(finalPayable))
	fmt.Println("========================================")
}
