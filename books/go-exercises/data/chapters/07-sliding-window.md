---
title: Sliding Window
slug: 07-sliding-window
difficulty: intermediate
language: go
---

# Sliding Window

## Theory

The sliding window technique is a method for processing sequential data (arrays, strings, slices) by maintaining a "window" — a contiguous subrange of elements — that moves across the data. Instead of recalculating results from scratch for every possible subrange, the window slides forward by adding a new element on one end and removing an old element from the other. This incremental update turns what would be an O(n²) brute-force approach into an efficient O(n) solution. Sliding window problems come in two flavors: **fixed-size windows**, where the window length is given, and **variable-size (dynamic) windows**, where the window expands and contracts based on a condition.

For a fixed-size window, you first build the window over the first k elements, compute an initial result, then slide the window one position at a time — adding the new element entering the window and subtracting the element leaving it. This is ideal for problems like "maximum sum of any subarray of length k" or "moving averages."

Here is a simple fixed-size sliding window in Go that finds the maximum sum of any subarray of length k:

```go
package main

import "fmt"

func maxSumSubarray(nums []int, k int) int {
    windowSum := 0
    for i := 0; i < k; i++ {
        windowSum += nums[i]
    }
    maxSum := windowSum
    for i := k; i < len(nums); i++ {
        windowSum += nums[i] - nums[i-k] // slide: add new, remove old
        if windowSum > maxSum {
            maxSum = windowSum
        }
    }
    return maxSum
}

func main() {
    nums := []int{2, 1, 5, 1, 3, 2}
    fmt.Println("Max sum of subarray of size 3:", maxSumSubarray(nums, 3))
}
```

For variable-size windows, you typically use two pointers — `left` and `right` — that define the window boundaries. The `right` pointer expands the window to include more elements, and when a constraint is violated (e.g., the window contains too many distinct characters or the sum exceeds a threshold), the `left` pointer contracts it. This pattern is powerful for problems like "longest substring without repeating characters" or "smallest subarray with sum >= target."

```go
// Variable-size window pattern
left := 0
for right := 0; right < len(data); right++ {
    // Expand: include data[right] in the window

    for windowViolatesConstraint() {
        // Contract: exclude data[left] from the window
        left++
    }
    // Update the best result using the current window [left, right]
}
```

---

## Exercise 1: Maximum Average Subarray

**Difficulty**: Easy

**Description**: Given a slice of integers and an integer k, find the contiguous subarray of length k that has the maximum average value. Return that maximum average.

Use a fixed-size sliding window of length k. Compute the sum of the first k elements, then slide the window across the slice, updating the sum by adding the new element and subtracting the element that left the window.

```
Array: [1, 12, -5, -6, 50, 3]    k = 4

Window positions:
[ 1, 12, -5, -6] 50,  3   -> sum =  2, avg =  0.50
  1 [12, -5, -6, 50]  3   -> sum = 51, avg = 12.75  ← maximum
  1, 12 [-5, -6, 50,  3]  -> sum = 42, avg = 10.50
```

Given the array `[1, 12, -5, -6, 50, 3]` and `k = 4`, print each window's average and then the maximum average with exactly two decimal places.

**Expected Output**:
```
Window [0:4] avg = 0.50
Window [1:5] avg = 12.75
Window [2:6] avg = 10.50
Maximum average: 12.75
```

**Hints**:
- First compute the sum of elements from index 0 to k-1
- Slide the window: add nums[i], subtract nums[i-k]
- Track which window gives the highest sum (or average)
- Average = sum / k using float64 division

**Starter Code**:
```go
package main

import "fmt"

func maxAverageSubarray(nums []int, k int) float64 {
	// TODO: Compute the sum of the first window of size k
	// TODO: Slide the window across the array, printing each window's average
	// TODO: Track and return the maximum average
	return 0.0
}

func main() {
	nums := []int{1, 12, -5, -6, 50, 3}
	k := 4

	maxAvg := maxAverageSubarray(nums, k)
	fmt.Printf("Maximum average: %.2f\n", maxAvg)
}
```

## Exercise 2: Longest Substring Without Repeating Characters

**Difficulty**: Medium

**Description**: Given a string, find the length of the longest substring that contains no repeating characters. Use a variable-size sliding window with a map to track character positions.

```
String: "abcabcbb"

Sliding window expansion and contraction:

  a b c a b c b b
  [a]                -> length 1, no repeats
  [a b]              -> length 2, no repeats
  [a b c]            -> length 3, no repeats
  [a b c a]          -> 'a' repeats! contract left past first 'a'
    [b c a]          -> length 3, no repeats
    [b c a b]        -> 'b' repeats! contract left past first 'b'
      [c a b]        -> length 3, no repeats
      [c a b c]      -> 'c' repeats! contract left past first 'c'
        [a b c]      -> length 3, no repeats
        [a b c b]    -> 'b' repeats! contract left past first 'b'
          [c b]      -> length 2, no repeats
          [c b b]    -> 'b' repeats! contract left past first 'b'
            [b]      -> length 1, no repeats

Longest substring without repeating: 3 ("abc")
```

Test with the following strings and print the longest non-repeating substring length for each:
- `"abcabcbb"` → 3
- `"bbbbb"` → 1
- `"pwwkew"` → 3

**Expected Output**:
```
"abcabcbb" -> 3
"bbbbb" -> 1
"pwwkew" -> 3
```

**Hints**:
- Use a map to store the last seen index of each character
- When a character is seen again and its last index is within the current window, move `left` to one past that index
- The window size at any point is `right - left + 1`
- Update the maximum length after each expansion

**Starter Code**:
```go
package main

import "fmt"

func longestUniqueSubstring(s string) int {
	// TODO: Use a map to track the last index of each character
	// TODO: Expand right pointer, contract left when a repeat is found
	// TODO: Track and return the maximum window size
	return 0
}

func main() {
	tests := []string{"abcabcbb", "bbbbb", "pwwkew"}
	for _, s := range tests {
		fmt.Printf("%q -> %d\n", s, longestUniqueSubstring(s))
	}
}
```

## Exercise 3: Minimum Window Substring

**Difficulty**: Hard

**Description**: Given a string `s` and a string `t`, find the smallest substring of `s` that contains all characters of `t` (including duplicates). If no such window exists, return an empty string. This is a classic variable-size sliding window problem that requires tracking character frequencies.

```
s = "ADOBECODEBANC"    t = "ABC"

Slide a window over s, expanding right until all of A, B, C are covered,
then contract left to find the minimum:

  A D O B E C O D E B A  N  C
  [A]                           -> has A, need B,C
  [A D]                         -> has A, need B,C
  [A D O]                       -> has A, need B,C
  [A D O B]                     -> has A,B, need C
  [A D O B E]                   -> has A,B, need C
  [A D O B E C]                 -> has A,B,C ✓ window="ADOBEC" len=6
    [D O B E C]                 -> lost A, need A
    ...expand right...
  [        C O D E B A]         -> has A,B,C ✓ window="CODEBA" len=6
              [D E B A N C]     -> has A,B,C ✓ window="DEBANC" len=6
              ...contract...
                  [B A N C]     -> has A,B,C ✓ window="BANC" len=4 ← minimum!
                    [A N C]     -> lost B, need B

Result: "BANC" (length 4)
```

**Expected Output**:
```
s="ADOBECODEBANC", t="ABC" -> "BANC"
s="a", t="a" -> "a"
s="a", t="aa" -> ""
```

**Hints**:
- Build a frequency map for `t` to know how many of each character you need
- Use a counter to track how many characters from `t` are satisfied in the current window
- Expand `right` to grow the window until all characters are covered
- Once covered, contract `left` to shrink the window while it still covers all characters, updating the minimum
- A character is "satisfied" when its count in the window meets or exceeds its count in `t`

**Starter Code**:
```go
package main

import "fmt"

func minWindowSubstring(s string, t string) string {
	// TODO: Build frequency map for t
	// TODO: Use sliding window with left/right pointers
	// TODO: Expand right until all chars of t are covered
	// TODO: Contract left to find minimum window
	// TODO: Return the smallest valid window
	return ""
}

func main() {
	tests := []struct {
		s, t string
	}{
		{"ADOBECODEBANC", "ABC"},
		{"a", "a"},
		{"a", "aa"},
	}
	for _, tc := range tests {
		result := minWindowSubstring(tc.s, tc.t)
		fmt.Printf("s=%q, t=%q -> %q\n", tc.s, tc.t, result)
	}
}
```