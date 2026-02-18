package main

import "fmt"

func bubbleSort(temps []int) {
	n := len(temps)
	for i := 0; i < n-1; i++ {
		swapped := false
		for j := 0; j < n-1-i; j++ {
			// TODO: Compare temps[j] and temps[j+1]
			// If temps[j] is greater, swap them
			if temps[j] > temps[j+1] {
				temps[j], temps[j+1] = temps[j+1], temps[j]
				swapped = true
			}
		}
		if !swapped {
			break
		}
		fmt.Printf("After pass %d: %v\n", i+1, temps)
	}
}

func main() {
	temps := []int{29, 15, 37, 22, 10}
	fmt.Println("Original:", temps)
	bubbleSort(temps)
	fmt.Println("Sorted temperatures:", temps)
}
