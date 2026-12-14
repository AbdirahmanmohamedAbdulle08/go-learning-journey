// product inventory management system
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

type Product struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Quantity int     `json:"quantity"`
}

func validatePrice(price float64) error {
	if math.IsNaN(price) || math.IsInf(price, 0) {
		return errors.New("price must be a valid finite number")
	}
	if price < 0 {
		return errors.New("price cannot be negative")
	}
	return nil
}

func NewProduct(id int, name string, price float64, quantity int) (*Product, error) {
	if id <= 0 {
		return nil, errors.New("product ID must be greater than 0")
	}
	if strings.TrimSpace(name) == "" {
		return nil, errors.New("product name cannot be empty")
	}
	if err := validatePrice(price); err != nil {
		return nil, err
	}
	if quantity < 0 {
		return nil, errors.New("quantity cannot be negative")
	}

	return &Product{
		ID:       id,
		Name:     strings.TrimSpace(name),
		Price:    price,
		Quantity: quantity,
	}, nil
}

func (p Product) DisplayInfo() {
	fmt.Printf("ID: %-4d | Name: %-20s | Price: $%-8.2f | Qty: %-5d | Total: $%.2f\n",
		p.ID, p.Name, p.Price, p.Quantity, p.TotalValue())
}

func (p Product) TotalValue() float64 {
	return p.Price * float64(p.Quantity)
}

type Storage interface {
	Save(products []Product) error
	Load() ([]Product, error)
}

type FileManager struct {
	Filename string
}

func NewFileManager(filename string) *FileManager {
	return &FileManager{Filename: filename}
}

func (fm *FileManager) writeLog(count int) error {
	logFile, err := os.OpenFile("inventory.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}

	_, writeErr := fmt.Fprintf(logFile, "Saved %d products to %s\n", count, fm.Filename)
	closeErr := logFile.Close()

	if writeErr != nil {
		return writeErr
	}
	return closeErr
}

func (fm *FileManager) Save(products []Product) error {
	data, err := json.MarshalIndent(products, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal products to JSON: %w", err)
	}

	if err := os.WriteFile(fm.Filename, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	if err := fm.writeLog(len(products)); err != nil {
		fmt.Printf("[Warning]: Failed to write audit log: %v\n", err)
	}

	return nil
}

func (fm *FileManager) Load() ([]Product, error) {
	if _, err := os.Stat(fm.Filename); os.IsNotExist(err) {
		return nil, fmt.Errorf("file '%s' does not exist", fm.Filename)
	}

	data, err := os.ReadFile(fm.Filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	if len(strings.TrimSpace(string(data))) == 0 {
		return []Product{}, nil
	}

	var rawProducts []Product
	if err := json.Unmarshal(data, &rawProducts); err != nil {
		return nil, fmt.Errorf("invalid JSON format in file: %w", err)
	}

	seenIDs := make(map[int]bool)
	validProducts := make([]Product, 0, len(rawProducts))

	for i, raw := range rawProducts {
		if seenIDs[raw.ID] {
			return nil, fmt.Errorf("invalid data in file at entry %d: duplicate product ID %d", i+1, raw.ID)
		}

		validProd, err := NewProduct(raw.ID, raw.Name, raw.Price, raw.Quantity)
		if err != nil {
			return nil, fmt.Errorf("invalid data in file at entry %d (ID %d): %w", i+1, raw.ID, err)
		}

		seenIDs[raw.ID] = true
		validProducts = append(validProducts, *validProd)
	}

	return validProducts, nil
}

type Inventory struct {
	Products []Product
	Storage  Storage
}

func NewInventory(storage Storage) *Inventory {
	return &Inventory{
		Products: []Product{},
		Storage:  storage,
	}
}

func (inv *Inventory) FindIndexByID(id int) int {
	for i, p := range inv.Products {
		if p.ID == id {
			return i
		}
	}
	return -1
}

func (inv *Inventory) AddProduct(p Product) error {
	if inv.FindIndexByID(p.ID) != -1 {
		return fmt.Errorf("product with ID %d already exists", p.ID)
	}
	inv.Products = append(inv.Products, p)
	return nil
}

func (inv *Inventory) ViewAll() {
	if len(inv.Products) == 0 {
		fmt.Println("\n[!] No products found in inventory.")
		return
	}
	fmt.Println("\n-------------------------------------------------------------------------")
	for _, p := range inv.Products {
		p.DisplayInfo()
	}
	fmt.Println("-------------------------------------------------------------------------")
}

func (inv *Inventory) SearchByID(id int) (*Product, error) {
	idx := inv.FindIndexByID(id)
	if idx == -1 {
		return nil, fmt.Errorf("product with ID %d not found", id)
	}
	return &inv.Products[idx], nil
}

func (inv *Inventory) UpdateProduct(id int, name string, price float64, quantity int) error {
	idx := inv.FindIndexByID(id)
	if idx == -1 {
		return fmt.Errorf("product with ID %d not found", id)
	}

	updatedProd, err := NewProduct(id, name, price, quantity)
	if err != nil {
		return err
	}

	inv.Products[idx] = *updatedProd
	return nil
}

func (inv *Inventory) DeleteProduct(id int) error {
	idx := inv.FindIndexByID(id)
	if idx == -1 {
		return fmt.Errorf("product with ID %d not found", id)
	}
	inv.Products = append(inv.Products[:idx], inv.Products[idx+1:]...)
	return nil
}

func (inv *Inventory) CalculateTotalInventoryValue() float64 {
	var total float64
	for _, p := range inv.Products {
		total += p.TotalValue()
	}
	return total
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
			return "", fmt.Errorf("input stream closed: %w", io.EOF)
		}
		return "", fmt.Errorf("failed to read input: %w", err)
	}
	return strings.TrimSpace(input), nil
}

func readInt(reader *bufio.Reader, prompt string) (int, error) {
	input, err := readInput(reader, prompt)
	if err != nil {
		return 0, err
	}
	val, err := strconv.Atoi(input)
	if err != nil {
		return 0, errors.New("please enter a valid integer")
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
		return 0, errors.New("please enter a valid price (e.g., 19.99)")
	}
	if err := validatePrice(val); err != nil {
		return 0, err
	}
	return val, nil
}

func handleInputError(err error) bool {
	if errors.Is(err, io.EOF) {
		fmt.Println("\n[!] Input closed (EOF). Exiting program.")
		return true
	}
	fmt.Println("[Error]:", err)
	return false
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	fileManager := NewFileManager("products.json")
	inventory := NewInventory(fileManager)

	if loadedProducts, err := inventory.Storage.Load(); err == nil {
		inventory.Products = loadedProducts
		fmt.Printf("[✓] Loaded %d product(s) from products.json\n", len(loadedProducts))
	}

	for {
		fmt.Println("\n================================")
		fmt.Println("   PRODUCT INVENTORY SYSTEM")
		fmt.Println("================================")
		fmt.Println("1. Add Product")
		fmt.Println("2. View All Products")
		fmt.Println("3. Search Product")
		fmt.Println("4. Update Product")
		fmt.Println("5. Delete Product")
		fmt.Println("6. Calculate Inventory Value")
		fmt.Println("7. Save Products")
		fmt.Println("8. Load Products")
		fmt.Println("9. Exit")
		fmt.Println()

		choice, err := readInt(reader, "Choose an option: ")
		if err != nil {
			if handleInputError(err) {
				return
			}
			continue
		}

		switch choice {
		case 1:
			id, err := readInt(reader, "Enter Product ID: ")
			if err != nil {
				if handleInputError(err) {
					return
				}
				continue
			}
			name, err := readInput(reader, "Enter Product Name: ")
			if err != nil {
				if handleInputError(err) {
					return
				}
				continue
			}
			price, err := readFloat(reader, "Enter Product Price: ")
			if err != nil {
				if handleInputError(err) {
					return
				}
				continue
			}
			qty, err := readInt(reader, "Enter Product Quantity: ")
			if err != nil {
				if handleInputError(err) {
					return
				}
				continue
			}

			prod, err := NewProduct(id, name, price, qty)
			if err != nil {
				fmt.Println("[Error]:", err)
				continue
			}

			if err := inventory.AddProduct(*prod); err != nil {
				fmt.Println("[Error]:", err)
			} else {
				fmt.Println("[✓] Product added successfully!")
			}

		case 2:
			inventory.ViewAll()

		case 3:
			id, err := readInt(reader, "Enter Product ID to search: ")
			if err != nil {
				if handleInputError(err) {
					return
				}
				continue
			}
			prod, err := inventory.SearchByID(id)
			if err != nil {
				fmt.Println("[Error]:", err)
			} else {
				fmt.Println("\n--- Product Found ---")
				prod.DisplayInfo()
			}

		case 4:
			id, err := readInt(reader, "Enter Product ID to update: ")
			if err != nil {
				if handleInputError(err) {
					return
				}
				continue
			}
			if _, err := inventory.SearchByID(id); err != nil {
				fmt.Println("[Error]:", err)
				continue
			}

			name, err := readInput(reader, "Enter New Name: ")
			if err != nil {
				if handleInputError(err) {
					return
				}
				continue
			}
			price, err := readFloat(reader, "Enter New Price: ")
			if err != nil {
				if handleInputError(err) {
					return
				}
				continue
			}
			qty, err := readInt(reader, "Enter New Quantity: ")
			if err != nil {
				if handleInputError(err) {
					return
				}
				continue
			}

			if err := inventory.UpdateProduct(id, name, price, qty); err != nil {
				fmt.Println("[Error]:", err)
			} else {
				fmt.Println("[✓] Product updated successfully!")
			}

		case 5:
			id, err := readInt(reader, "Enter Product ID to delete: ")
			if err != nil {
				if handleInputError(err) {
					return
				}
				continue
			}
			if err := inventory.DeleteProduct(id); err != nil {
				fmt.Println("[Error]:", err)
			} else {
				fmt.Println("[✓] Product deleted successfully!")
			}

		case 6:
			total := inventory.CalculateTotalInventoryValue()
			fmt.Printf("\nTotal Inventory Value: $%.2f\n", total)

		case 7:
			if err := inventory.Storage.Save(inventory.Products); err != nil {
				fmt.Println("[Error]: Failed to save products:", err)
			} else {
				fmt.Println("[✓] Products saved successfully!")
			}
		case 8:
			loadedProducts, err := inventory.Storage.Load()
			if err != nil {
				fmt.Println("[Error]:", err)
			} else {
				inventory.Products = loadedProducts
				fmt.Printf("[✓] Loaded %d product(s) from products.json!\n", len(loadedProducts))
			}
		case 9:
			fmt.Println("\n[!] Exiting the program. Goodbye!")
			return
		default:
			fmt.Println("[Error]: Invalid choice. Please select a valid option.")
		}
	}
}
