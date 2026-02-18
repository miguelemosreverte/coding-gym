package main

import "fmt"


// TODO: Find the largest gap between consecutive temperatures
// TODO: Print the largest gap and the two values that produced it
func main() {
    temperatures := []int{3, 7, 8, 12, 20, 25}

	largestGap := 0
	from := 0
	to := 0
	for i,_ := range temperatures {
		if i + 1 < len(temperatures) {
			gap := temperatures[i + 1] - temperatures[i]
			if (largestGap < gap) {
			  from = temperatures[i]
			  to = temperatures[i + 1]
			  largestGap = gap
			}
		}
	}

	fmt.Printf("Temperatures: %v\n", temperatures)
	fmt.Printf("Largest gap: %d\n", largestGap)
	fmt.Printf("Between %d and %d\n", from, to)

}