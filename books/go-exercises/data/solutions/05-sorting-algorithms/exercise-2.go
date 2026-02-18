package main

import "fmt"

func selectionSortInventory(names []string, prices []float64) {
	n := len(prices)
	for i := 0; i < n-1; i++ {
		minIdx := i
		// TODO: Find the index of the minimum price in prices[i+1:]
		for j := i + 1; j < n; j++ {
			// Compare prices[j] with prices[minIdx]
			if prices[j] < prices[minIdx] {
				minIdx = j
			}
		}

		// TODO: Swap both prices[i] with prices[minIdx]
		//       and names[i] with names[minIdx]
		prices[i], prices[minIdx] = prices[minIdx], prices[i]
		names[i], names[minIdx] = names[minIdx], names[i]

		fmt.Printf("Step %d: Selected %s ($%.2f) -> position %d\n", i+1, names[i], prices[i], i+1)
	}
}

func main() {
	names := []string{"Keyboard", "Mouse", "Monitor", "Headset", "Webcam"}
	prices := []float64{75.00, 25.00, 300.00, 50.00, 40.00}

	fmt.Println("=== Warehouse Inventory Sort ===")

	// Print unsorted inventory
	fmt.Print("Unsorted: [")
	for i := 0; i < len(names); i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Printf("{%s $%.2f}", names[i], prices[i])
	}
	fmt.Println("]")
	fmt.Println()

	selectionSortInventory(names, prices)

	fmt.Println()
	fmt.Println("Sorted inventory:")
	for i := 0; i < len(names); i++ {
		fmt.Printf("  %d. %-10s - $%.2f\n", i+1, names[i], prices[i])
	}
}
