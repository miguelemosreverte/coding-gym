---
title: Sliding Window
slug: 08-sliding-window
difficulty: intermediate
language: go
---

# Sliding Window

## Theory

The sliding window technique is a method for processing sequential data (arrays, strings, slices) by maintaining a "window" — a contiguous subrange of elements — that moves across the data. Instead of recalculating results from scratch for every possible subrange, the window slides forward by adding a new element on one end and removing an old element from the other. This incremental update turns what would be an O(n²) brute-force approach into an efficient O(n) solution. Sliding window problems come in two flavors: **fixed-size windows**, where the window length is given, and **variable-size (dynamic) windows**, where the window expands and contracts based on a condition.

For a fixed-size window, you first build the window over the first `k` elements, compute an initial result, then slide one position at a time — adding the new element entering the window and subtracting the element leaving it. Here is a minimal example in Go:

```go
windowSum := 0
for i := 0; i < k; i++ {
    windowSum += arr[i]
}
maxSum := windowSum
for i := k; i < len(arr); i++ {
    windowSum += arr[i] - arr[i-k] // slide: add new, remove old
    if windowSum > maxSum {
        maxSum = windowSum
    }
}
```

For variable-size windows, you use two pointers — `start` and `end` — that define the window boundaries. The `end` pointer expands the window to include more elements, and when a constraint is violated the `start` pointer contracts it. This pattern is powerful for problems like "smallest subarray with sum >= target" or "longest substring without repeating characters."

```go
start := 0
for end := 0; end < len(data); end++ {
    // Expand: include data[end] in the window
    for windowViolatesConstraint() {
        // Contract: exclude data[start] from the window
        start++
    }
    // Update the best result using the current window [start, end]
}
```

---

## Exercise 1: Slide and Seek — The Fixed Window Shuffle

**Difficulty**: Easy

**Description**: In the sliding window technique, once you've computed the sum of the first window, you don't need to recalculate the entire sum from scratch for each subsequent position. Instead, you *slide* the window forward by one element: add the new element entering the window on the right and subtract the element leaving the window on the left.

```
Array: [2, 1, 5, 1, 3, 2, 8, 4, 6]   k=3

Step 1:  [2  1  5] 1  3  2  8  4  6   sum = 8
Step 2:   2 [1  5  1] 3  2  8  4  6   sum = 8 - 2 + 1 = 7
                                            ~~~   ^       ^
                                            old   remove  add
```

Your task is to implement the single line inside the sliding loop of `maxSumFixedWindow` that updates `windowSum` by adding the new element (`arr[i]`) and removing the element that just left the window (`arr[i-k]`). Look for the `// TODO` comment in the starter code.

**Expected Output**:
```
=== Fixed Window: Max Sum of 3 Consecutive Elements ===
Array: [2 1 5 1 3 2 8 4 6]
Window size: 3
Max sum of 3 consecutive elements: 18

=== Variable Window: Smallest Subarray with Sum >= 15 ===
Array: [4 2 1 7 8 1 2 8 1 0]
Target sum: 15
Smallest subarray length with sum >= 15: 2
Subarray: [7 8]

=== Fixed Window: Moving Average ===
Data stream: [3 5 7 2 8 10 11 65 72 81]
Window size: 3
Moving averages: [5.00 4.67 5.67 6.67 9.67 28.67 49.33 72.67]

=== Variable Window: Longest Substring Without Repeating Characters ===
String: "abcabcbbxyz"
Longest substring without repeating: 4 ("bxyz")
String: "bbbbb"
Longest substring without repeating: 1 ("b")
String: "pwwkew"
Longest substring without repeating: 3 ("wke")
```

**Hints**:
- You need to update `windowSum` in a single expression using `+=` with both the new element and the old element.
- The new element entering the window is at index `i`, and the element leaving is at index `i-k`.
- Think of it as: `windowSum = windowSum + newElement - oldElement`.

**Starter Code**:
```go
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
	for i := k; i < n; i++ {
		// TODO: Slide the window by adding arr[i] and subtracting arr[i-k] from windowSum
		if windowSum > maxSum {
			maxSum = windowSum
		}
	}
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
		for windowSum >= target {
			if end-start+1 < minLen {
				minLen = end - start + 1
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
```

## Exercise 2: Slide and Track — The Window Loop

**Difficulty**: Easy

**Description**: Now you need to implement the full fixed-window sliding loop. After computing the initial window sum, set `maxSum` to that value, then slide the window across the rest of the array — at each step adding the new element and subtracting the one that left. Track the maximum sum seen.

```
Array: [2  1  5  1  3  2  8  4  6]    k=3

[2  1  5]                       windowSum = 8,  maxSum = 8
    [1  5  1]                   windowSum = 7,  maxSum = 8
       [5  1  3]                windowSum = 9,  maxSum = 9
                 ...
                     [8  4  6]  windowSum = 18, maxSum = 18
```

Each slide adds the new element entering the window (`arr[i]`) and removes the element leaving (`arr[i-k]`). Fill in the TODO section to initialize `maxSum` and perform this sliding loop.

**Expected Output**:
```
=== Fixed Window: Max Sum of 3 Consecutive Elements ===
Array: [2 1 5 1 3 2 8 4 6]
Window size: 3
Max sum of 3 consecutive elements: 18

=== Variable Window: Smallest Subarray with Sum >= 15 ===
Array: [4 2 1 7 8 1 2 8 1 0]
Target sum: 15
Smallest subarray length with sum >= 15: 2
Subarray: [7 8]

=== Fixed Window: Moving Average ===
Data stream: [3 5 7 2 8 10 11 65 72 81]
Window size: 3
Moving averages: [5.00 4.67 5.67 6.67 9.67 28.67 49.33 72.67]

=== Variable Window: Longest Substring Without Repeating Characters ===
String: "abcabcbbxyz"
Longest substring without repeating: 4 ("bxyz")
String: "bbbbb"
Longest substring without repeating: 1 ("b")
String: "pwwkew"
Longest substring without repeating: 3 ("wke")
```

**Hints**:
- Start by setting `maxSum` equal to the initial `windowSum` — that's your baseline before sliding.
- In the loop, slide the window by adding `arr[i]` and subtracting `arr[i-k]`, then compare `windowSum` against `maxSum`.
- The loop should start at index `k` (the first position after the initial window) and go up to `n`.

**Starter Code**:
```go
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
	// TODO: Initialize maxSum with the current windowSum
	// TODO: Loop from index k to n, sliding the window by adding arr[i] and subtracting arr[i-k]
	// TODO: Inside the loop, update maxSum if windowSum is greater
	// TODO: Return maxSum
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
		for windowSum >= target {
			if end-start+1 < minLen {
				minLen = end - start + 1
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
```

## Exercise 3: Slide and Shrink — Mastering Both Window Motions

**Difficulty**: Medium

**Description**: In this exercise you'll implement the two core "motion" patterns of sliding window algorithms side by side. First, in `maxSumFixedWindow`, you need to slide a fixed-size window across the array — at each step, add the new element entering the window and subtract the element leaving it, while tracking the maximum sum seen so far. Second, in `smallestSubarrayWithSum`, you need to implement the contraction loop — once the window sum meets or exceeds the target, shrink the window from the left to find the smallest valid subarray.

```
Fixed window slide (maxSumFixedWindow):

  [2  1  5] 1  3  2  8  4  6    sum=8
   2 [1  5  1] 3  2  8  4  6    sum=7   (add 1, subtract 2)
   2  1 [5  1  3] 2  8  4  6    sum=9   (add 3, subtract 1)
   ...slide right, track max...

Variable window contraction (smallestSubarrayWithSum):

   4  2  1 [7  8] 1  2  8  1  0   sum=15 ≥ 15, length=2 ✓
              ↑shrink from left until sum < target
```

Complete the two TODO sections: the fixed window slide loop (lines 24–30) and the variable window's inner contraction loop (lines 43–48).

**Expected Output**:
```
=== Fixed Window: Max Sum of 3 Consecutive Elements ===
Array: [2 1 5 1 3 2 8 4 6]
Window size: 3
Max sum of 3 consecutive elements: 18

=== Variable Window: Smallest Subarray with Sum >= 15 ===
Array: [4 2 1 7 8 1 2 8 1 0]
Target sum: 15
Smallest subarray length with sum >= 15: 2
Subarray: [7 8]

=== Fixed Window: Moving Average ===
Data stream: [3 5 7 2 8 10 11 65 72 81]
Window size: 3
Moving averages: [5.00 4.67 5.67 6.67 9.67 28.67 49.33 72.67]

=== Variable Window: Longest Substring Without Repeating Characters ===
String: "abcabcbbxyz"
Longest substring without repeating: 4 ("bxyz")
String: "bbbbb"
Longest substring without repeating: 1 ("b")
String: "pwwkew"
Longest substring without repeating: 3 ("wke")
```

**Hints**:
- In the fixed window slide, each iteration adds `arr[i]` and removes `arr[i-k]` from `windowSum`, then compares against `maxSum`.
- The contraction loop uses `for windowSum >= target` — inside it, check if the current window is smaller than `minLen`, then shrink by subtracting `arr[start]` and incrementing `start`.
- Remember to update `bestStart` whenever you find a new minimum-length subarray, so you can report which subarray was found.

**Starter Code**:
```go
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
```

## Exercise 4: Three Windows, One Solution

**Difficulty**: Medium

**Description**: In this exercise you need to implement three different sliding window patterns: the fixed-window slide in `maxSumFixedWindow`, the variable-window contraction in `smallestSubarrayWithSum`, and the character-tracking window in `longestUniqueSubstring`.

```
Fixed Window:            Variable Window:          Unique Substring:
[2  1  5] → slide →     [4  2  1  7  8] → shrink  [a b c] → expand
 2 [1  5  1] +new -old     [1  7  8] sum>=15?       [a b c a] → repeat!
                                                       [b c a] → continue
```

**Expected Output**:
```
=== Fixed Window: Max Sum of 3 Consecutive Elements ===
Array: [2 1 5 1 3 2 8 4 6]
Window size: 3
Max sum of 3 consecutive elements: 18

=== Variable Window: Smallest Subarray with Sum >= 15 ===
Array: [4 2 1 7 8 1 2 8 1 0]
Target sum: 15
Smallest subarray length with sum >= 15: 2
Subarray: [7 8]

=== Fixed Window: Moving Average ===
Data stream: [3 5 7 2 8 10 11 65 72 81]
Window size: 3
Moving averages: [5.00 4.67 5.67 6.67 9.67 28.67 49.33 72.67]

=== Variable Window: Longest Substring Without Repeating Characters ===
String: "abcabcbbxyz"
Longest substring without repeating: 4 ("bxyz")
String: "bbbbb"
Longest substring without repeating: 1 ("b")
String: "pwwkew"
Longest substring without repeating: 3 ("wke")
```

**Hints**:
- In the fixed window slide, subtract `arr[i-k]` (the element leaving the window) and add `arr[i]` (the element entering), then compare with `maxSum`.
- In the variable window shrink, use a `for` loop that runs while `windowSum >= target`. Inside, check if the current window is smaller than `minLen`, then shrink by subtracting `arr[start]` and incrementing `start`.
- For character tracking, check if `s[end]` was seen at index `idx >= start`, and if so, move `start` to `idx + 1`. Then update `maxLen` and `bestStart` if the current window is longer, and record `charIndex[s[end]] = end`.

**Starter Code**:
```go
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
	for i := k; i < n; i++ {
		// TODO: Slide the window forward by adding arr[i] and subtracting arr[i-k]
		// TODO: Update maxSum if windowSum is greater
	}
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
		// TODO: While windowSum >= target, check if current window (end-start+1) is smaller than minLen
		// TODO: If so, update minLen and bestStart
		// TODO: Shrink window by subtracting arr[start] and incrementing start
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
		// TODO: If s[end] exists in charIndex at index idx and idx >= start, move start to idx + 1
		// TODO: If current window length (end-start+1) > maxLen, update maxLen and bestStart
		// TODO: Record charIndex[s[end]] = end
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
```

## Exercise 5: The Complete Window Workshop

**Difficulty**: Hard

**Description**: You've learned the individual pieces — now it's time to build the entire sliding window toolkit from scratch. In this capstone exercise, you must implement all four sliding window algorithms: fixed-window maximum sum, variable-window smallest subarray, fixed-window moving average, and variable-window longest unique substring.

Each algorithm follows the same core pattern but with important variations:

```
Fixed Window (size k):                Variable Window:
┌───┬───┬───┐                         ┌───┬───┬───┬───┬───┐
│ a │ b │ c │ d   e   f              │ a │ b │ c │ d │ e │ f
└───┴───┴───┘                         └───┴───┴───┴───┴───┘
    ┌───┬───┬───┐                       shrink ◄──┐  ┌──► expand
    │ b │ c │ d │ e   f               when condition met
    └───┴───┴───┘
```

You need to complete the sliding logic in `maxSumFixedWindow` (lines 19–30), the shrinking inner loop in `smallestSubarrayWithSum` (lines 40–52), the slide-and-append logic in `movingAverage` (lines 64–72), and the full character-tracking loop in `longestUniqueSubstring` (lines 77–88). All four functions share the pattern of maintaining a window with left/right boundaries, but each uses it differently.

**Expected Output**:
```
=== Fixed Window: Max Sum of 3 Consecutive Elements ===
Array: [2 1 5 1 3 2 8 4 6]
Window size: 3
Max sum of 3 consecutive elements: 18

=== Variable Window: Smallest Subarray with Sum >= 15 ===
Array: [4 2 1 7 8 1 2 8 1 0]
Target sum: 15
Smallest subarray length with sum >= 15: 2
Subarray: [7 8]

=== Fixed Window: Moving Average ===
Data stream: [3 5 7 2 8 10 11 65 72 81]
Window size: 3
Moving averages: [5.00 4.67 5.67 6.67 9.67 28.67 49.33 72.67]

=== Variable Window: Longest Substring Without Repeating Characters ===
String: "abcabcbbxyz"
Longest substring without repeating: 4 ("bxyz")
String: "bbbbb"
Longest substring without repeating: 1 ("b")
String: "pwwkew"
Longest substring without repeating: 3 ("wke")
```

**Hints**:
- For fixed windows (`maxSumFixedWindow`, `movingAverage`), first compute the sum of the initial k elements, then slide by adding the new element and subtracting the element leaving the window (`windowSum += arr[i] - arr[i-k]`).
- For `smallestSubarrayWithSum`, use an inner `for` loop (not `if`) to shrink the window from the left whenever the sum meets the target — the smallest valid window might require multiple shrinks.
- For `longestUniqueSubstring`, use a `map[byte]int` to store the last index of each character; when a repeat is found at or after `start`, jump `start` to one past the previous occurrence.
- Remember to track both the best length and the best starting index so you can return the actual substring/subarray, not just the length.

**Starter Code**:
```go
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
	// TODO: Initialize maxSum from the first window sum, then slide the window
	// from index k to n-1. For each step, add the new element and subtract the
	// element that left the window. Update maxSum if the current windowSum is
	// larger. Return maxSum.
}

// smallestSubarrayWithSum finds the smallest subarray with sum >= target
func smallestSubarrayWithSum(arr []int, target int) (int, int) {
	n := len(arr)
	minLen := math.MaxInt64
	start := 0
	windowSum := 0
	bestStart := 0
	// TODO: Iterate end from 0 to n-1, adding arr[end] to windowSum each step.
	// While windowSum >= target, check if the current window (end-start+1) is
	// smaller than minLen — if so, update minLen and bestStart. Then shrink by
	// subtracting arr[start] and incrementing start. After the loop, if minLen
	// was never updated return (0, -1), otherwise return (minLen, bestStart).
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
	// TODO: Append the average of the first window (float64(windowSum)/float64(k)).
	// Then slide from index k to n-1: update windowSum by adding data[i] and
	// subtracting data[i-k], and append each new average. Return averages.
}

// longestUniqueSubstring finds the longest substring without repeating characters
func longestUniqueSubstring(s string) (int, string) {
	charIndex := make(map[byte]int)
	maxLen := 0
	bestStart := 0
	start := 0
	// TODO: Iterate end from 0 to len(s)-1. If s[end] is already in charIndex
	// at an index >= start, move start to idx+1. If the current window length
	// (end-start+1) exceeds maxLen, update maxLen and bestStart. Store s[end]'s
	// index in charIndex. After the loop, return maxLen and the substring
	// s[bestStart : bestStart+maxLen].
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
```

