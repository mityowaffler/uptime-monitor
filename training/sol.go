package main

import (
	"errors"
	"fmt"
)

// ==========================================
// 1. STRUCT (Defined above main)
// ==========================================
// A custom blueprint for a Store Item
type Item struct {
	Name  string
	Price float64
}

type Kurva struct {
	Cici string
	Broiki int
}

func main() {
	// ==========================================
	// 2. ARRAY (Fixed size - cannot grow/shrink)
	// ==========================================
	// Example: A store is strictly open 3 specific days

	openDays := [3]string{"Mon", "Wed", "Fri"}
	fmt.Println("Array (Fixed):", openDays)

	// ==========================================
	// 3. SLICE (Dynamic size - grows on demand)
	// ==========================================
	// Example: A customer's shopping cart

	cart := []string{"Coffee Mug"}
	cart = append(cart, "T-Shirt", "Sticker") // Add items anytime
	fmt.Println("Slice (Dynamic):", cart)

	checkOutPrice := []float64{}
	checkOutPrice = append(checkOutPrice, 13, 24)
	fmt.Println("Item prices until now: ", checkOutPrice)

	// ==========================================
	// 4. MAP (Key -> Value lookup)
	// ==========================================
	// Example: Quick price lookup by product name
	prices := map[string]int{
		"Coffee Mug": 15,
		"T-Shirt":    25,
	}
	prices["Sticker"] = 3 // Add a new key-value pair
	fmt.Println("Map Lookup (T-Shirt price):", prices["T-Shirt"])
	//fmt.Println("Map of all added prices untill now: ", prices)

	for item, money := range prices{
		fmt.Println(item, "price:", money)
	}

	// ==========================================
	// 5. USING THE STRUCT
	// ==========================================
	// Creating an actual item from our Item blueprint
	mug := Item{Name: "Coffee Mug", Price: 15.99}
	fmt.Println("Struct:", mug.Name, "costs", mug.Price)

	// ==========================================
	// 6. 'any' TYPE (Holds anything)
	// ==========================================
	// Example: A promo box that can hold text OR a number
	var promoBadge any = "50% OFF"
	fmt.Println("Any (as string):", promoBadge)

	promoBadge = 50 // Switched to an int without any error
	fmt.Println("Any (as int):", promoBadge)

	// ==========================================
	// 7. 'func(int) int' (Function inside a variable)
	// ==========================================
	// Example: A reusable discount calculator
	applyDiscount := func(price int) int {
		return price - 5
	}
	fmt.Println("Func variable result:", applyDiscount(20))

	// ==========================================
	// 8. 'error' TYPE (Safe problem handling)
	// ==========================================
	// Example: Checking if a purchase can go through
	balance := 10
	cost := 25

	var purchaseErr error = nil // nil means "no error yet"

	if cost > balance {
		purchaseErr = errors.New("not enough money in balance")
	}

	if purchaseErr != nil {
		fmt.Println("Error caught:", purchaseErr)
	}


rusa := Kurva{Cici: "Golqami cici", Broiki: 1}
fmt.Println("Rusata kurva s", rusa.Cici, "ima tochno", rusa.Broiki, "broika")
}