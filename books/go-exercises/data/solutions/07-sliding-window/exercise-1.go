package main

import "fmt"

func maxAverageSubarray(nums []int, k int) (maxAverage float64) {
	// TODO: Compute the sum of the first window of size k
	window := nums[0:k]
	average := 0.0
	sum := 0.0
	for _, x := range window {
		sum += float64(x)
	}
	average = sum / float64(k)
	maxAverage = average
	fmt.Printf("Window [%d:%d] avg = %.2f\n", 0, k, average)
	// TODO: Slide the window across the array, printing each window's average
	for i := 1; i <= len(nums)-k; i++ {
		sum = sum + float64(nums[i+k-1]) - float64(nums[i-1])
		average = sum / float64(k)
		fmt.Printf("Window [%d:%d] avg = %.2f\n", i, i+k, average)
		if average > maxAverage {
			maxAverage = average
		}
	}	
	return
}

func main() {
	nums := []int{1, 12, -5, -6, 50, 3}
	k := 4

	maxAvg := maxAverageSubarray(nums, k)
	fmt.Printf("Maximum average: %.2f\n", maxAvg)
}
