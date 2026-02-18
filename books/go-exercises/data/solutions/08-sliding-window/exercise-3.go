package main

import (
	"fmt"
	"math"
	"strings"
)

// maxSumFixedWindow finds the maximum sum of k consecutive elements
func maxSumFixedWindow(arr []int, k int) int {
	n := len(arr)
	if n < k {
		return 0
	}
	windowSum := 0
	for i := 0; i < k; i++ {
		windowSum += arr[i]
	}
	maxSum := windowSum

	for i := k; i < len(arr); i++ {
		windowSum += arr[i]
		windowSum -= arr[i-k]
		maxSum = max(maxSum, windowSum)
	}
	// TODO: Slide the window from index k to n-1. For each position, add the new element
	// entering the window and subtract the element leaving. Update maxSum if windowSum is larger.
	return maxSum
}

// smallestSubarrayWithSum finds the smallest subarray with sum >= target
func smallestSubarrayWithSum(arr []int, target int) (int, int) {
	n := len(arr)
	minLen := math.MaxInt64
	start := 0
	windowSum := 0
	bestStart := 0
	for end := 0; end < n; end++ {
		windowSum += arr[end]
		// TODO: While windowSum >= target, check if the current window (end-start+1) is
		// smaller than minLen. If so, update minLen and bestStart. Then shrink the window
		// by subtracting arr[start] from windowSum and incrementing start.
		for windowSum >= target {
			currentWindow := end - start + 1
			if currentWindow < minLen {
				minLen = currentWindow
				bestStart = start
			}
			windowSum -= arr[start]
			start++
		}
	}
	if minLen == math.MaxInt64 {
		return 0, -1
	}
	return minLen, bestStart
}

// movingAverage calculates moving averages with a fixed window
func movingAverage(data []int, k int) []float64 {
	n := len(data)
	if n < k {
		return nil
	}
	averages := make([]float64, 0, n-k+1)
	windowSum := 0
	for i := 0; i < k; i++ {
		windowSum += data[i]
	}
	averages = append(averages, float64(windowSum)/float64(k))
	for i := k; i < n; i++ {
		windowSum += data[i] - data[i-k]
		averages = append(averages, float64(windowSum)/float64(k))
	}
	return averages
}

// longestUniqueSubstring finds the longest substring without repeating characters
func longestUniqueSubstring(s string) (int, string) {
	charIndex := make(map[byte]int)
	maxLen := 0
	bestStart := 0
	start := 0
	for end := 0; end < len(s); end++ {
		if idx, found := charIndex[s[end]]; found && idx >= start {
			start = idx + 1
		}
		if end-start+1 > maxLen {
			maxLen = end - start + 1
			bestStart = start
		}
		charIndex[s[end]] = end
	}
	return maxLen, s[bestStart : bestStart+maxLen]
}

func main() {
	// Fixed Window: Max Sum
	arr1 := []int{2, 1, 5, 1, 3, 2, 8, 4, 6}
	k1 := 3
	fmt.Println("=== Fixed Window: Max Sum of 3 Consecutive Elements ===")
	fmt.Println("Array:", arr1)
	fmt.Println("Window size:", k1)
	fmt.Printf("Max sum of %d consecutive elements: %d\n", k1, maxSumFixedWindow(arr1, k1))

	// Variable Window: Smallest Subarray
	arr2 := []int{4, 2, 1, 7, 8, 1, 2, 8, 1, 0}
	target := 15
	fmt.Println("\n=== Variable Window: Smallest Subarray with Sum >= 15 ===")
	fmt.Println("Array:", arr2)
	fmt.Println("Target sum:", target)
	length, startIdx := smallestSubarrayWithSum(arr2, target)
	fmt.Printf("Smallest subarray length with sum >= %d: %d\n", target, length)
	fmt.Printf("Subarray: %v\n", arr2[startIdx:startIdx+length])

	// Fixed Window: Moving Average
	data := []int{3, 5, 7, 2, 8, 10, 11, 65, 72, 81}
	k2 := 3
	fmt.Println("\n=== Fixed Window: Moving Average ===")
	fmt.Println("Data stream:", data)
	fmt.Println("Window size:", k2)
	avgs := movingAverage(data, k2)
	parts := make([]string, len(avgs))
	for i, v := range avgs {
		parts[i] = fmt.Sprintf("%.2f", v)
	}
	fmt.Printf("Moving averages: [%s]\n", strings.Join(parts, " "))

	// Variable Window: Longest Unique Substring
	fmt.Println("\n=== Variable Window: Longest Substring Without Repeating Characters ===")
	testStrings := []string{"abcabcbbxyz", "bbbbb", "pwwkew"}
	for _, s := range testStrings {
		length, substr := longestUniqueSubstring(s)
		fmt.Printf("String: %q\n", s)
		fmt.Printf("Longest substring without repeating: %d (%q)\n", length, substr)
	}
}
