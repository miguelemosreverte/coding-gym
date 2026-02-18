package main

import "fmt"

func main() {
    sequence := []int{1, 2, 4, 5, 7, 8, 10, 11, 12, 15}



	missingNumbers := []int{}
	for i, _ := range sequence {
		if i + 1 != len(sequence) {
			if sequence[i] != sequence[i + 1] {
				from := sequence[i]
				to := sequence[i + 1]
				for j := from + 1; j < to; j++ {
					missingNumbers = append(missingNumbers, j) 
				}
			}
		}
	}

	fmt.Println("Sequence:", sequence)
	from := sequence[0]
	to := sequence[len(sequence)-1]
	fmt.Printf("Range: %d to %d\n", from, to)
	fmt.Printf("Missing %d number(s):\n", len(missingNumbers))
	for _, number := range missingNumbers {
		fmt.Printf("- %d\n", number)
	}

    // TODO: Determine and print the range (first to last element)
    // TODO: Find all missing numbers using gap analysis
    // TODO: Print the count of missing numbers and list each one
}