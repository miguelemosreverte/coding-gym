---
title: Two Pointers
slug: 03-two-pointers
difficulty: beginner
language: go
---

# Two Pointers

## Theory

The two pointers technique is one of the most fundamental algorithmic patterns in programming. The idea is simple: instead of using a single index to traverse a data structure, you use two indices (or "pointers") that move through the data in a coordinated way. These pointers can start from opposite ends and move toward each other, or they can both start from the beginning with one moving faster than the other. This approach often transforms a brute-force O(n²) solution into an elegant O(n) one.

The most common variant is the **opposing pointers** pattern, where one pointer starts at the beginning of a sorted slice and another starts at the end. Based on some condition — such as the sum of the two elements — you decide which pointer to move. Because the data is sorted, moving the left pointer right increases the value, while moving the right pointer left decreases it. This gives you precise control over your search.

Another variant is the **same-direction pointers** pattern (sometimes called the slow/fast pointer technique). Here, both pointers start at the beginning but advance at different speeds or under different conditions. This is useful for tasks like removing duplicates in-place or partitioning elements. The "slow" pointer tracks where the next valid element should go, while the "fast" pointer scans ahead.

Here is a basic example of opposing pointers that checks whether a string is a palindrome:

```go
func isPalindrome(s string) bool {
    left, right := 0, len(s)-1
    for left < right {
        if s[left] != s[right] {
            return false
        }
        left++
        right--
    }
    return true
}
```

And here is an example of same-direction pointers that removes duplicates from a sorted slice, returning the new length:

```go
func removeDuplicates(nums []int) int {
    if len(nums) == 0 {
        return 0
    }
    slow := 0
    for fast := 1; fast < len(nums); fast++ {
        if nums[fast] != nums[slow] {
            slow++
            nums[slow] = nums[fast]
        }
    }
    return slow + 1
}
```

---

## Exercise 1: Pair Sum in a Sorted Array

**Difficulty**: Easy

**Description**: You are given a sorted slice of integers and a target sum. Write a program that uses the two pointers technique to find a pair of numbers that add up to the target. Print the two numbers that form the pair. If a pair exists, print it in the format `Pair found: X + Y = target`. Use the sorted slice `[1, 3, 5, 7, 11, 14, 20]` and target `18`.

**Expected Output**:
```
Pair found: 7 + 11 = 18
```

**Hints**:
- Start with one pointer at index 0 and another at the last index.
- If the sum of the two elements is less than the target, move the left pointer right. If the sum is greater, move the right pointer left.
- Since the slice is sorted, this guarantees you will find the pair (if it exists) in a single pass.

**Starter Code**:
```go
package main

import "fmt"

func findPairSum(nums []int, target int) {
    // TODO: Use two pointers (left and right) to find a pair that sums to target
    // Print in format: Pair found: X + Y = target
}

func main() {
    nums := []int{1, 3, 5, 7, 11, 14, 20}
    target := 18
    findPairSum(nums, target)
}
```

---

## Exercise 2: Reverse Words in a Sentence

**Difficulty**: Medium

**Description**: Write a program that takes a sentence and reverses each individual word in place using the two pointers technique, while keeping the words in their original order. You will first split the sentence into words, then use two opposing pointers to reverse the characters within each word, and finally join them back together. Use the sentence `"hello world golang is fun"`.

**Expected Output**:
```
olleh dlrow gnalog si nuf
```

**Hints**:
- Convert each word into a byte slice so you can swap characters in place.
- Use a left pointer at the start and a right pointer at the end of the byte slice, swapping characters and moving both pointers inward.
- Use `strings.Split` to break the sentence into words and `strings.Join` to reassemble them after reversing.

**Starter Code**:
```go
package main

import (
    "fmt"
    "strings"
)

func reverseWord(word string) string {
    // TODO: Convert word to a byte slice, then use two pointers to reverse it
    // Return the reversed word as a string
    chars := []byte(word)
    _ = chars // use this slice
    return ""
}

func reverseWords(sentence string) string {
    // TODO: Split the sentence into words, reverse each word, and join them back
    _ = sentence
    return ""
}

func main() {
    sentence := "hello world golang is fun"
    fmt.Println(reverseWords(sentence))
}
```

---

## Exercise 3: Container With Most Water

**Difficulty**: Hard

**Description**: You are given a slice of non-negative integers where each integer represents the height of a vertical line drawn at that index. Two lines together with the x-axis form a container that can hold water. Write a program that uses the two pointers technique to find the maximum area of water the container can hold. The width between two lines at indices `i` and `j` is `j - i`, and the height of the container is the shorter of the two lines. Use the heights `[1, 8, 6, 2, 5, 4, 8, 3, 7]`. Print the maximum area and the indices of the two lines.

```
heights: [1, 8, 6, 2, 5, 4, 8, 3, 7]

    8           8
    |     6     |        7
    |     |  5  |     |  |
    |     |  |  4  |  |  |
    |     |  |  |  |  |  3
    |     |  2  |  |  |  |  |
    1  |  |  |  |  |  |  |  |
    |  |  |  |  |  |  |  |  |
   ─┴──┴──┴──┴──┴──┴──┴──┴──┴─
    0  1  2  3  4  5  6  7  8

    L ◄──── water area ────► R
       area = min(8,7) × (8-1) = 49
```

**Expected Output**:
```
Max area: 49
Between indices 1 and 8 (heights 8 and 7)
```

**Hints**:
- Place the left pointer at index 0 and the right pointer at the last index. Calculate the area as `min(height[left], height[right]) * (right - left)`.
- Always move the pointer that points to the shorter line inward, because moving the taller one can never increase the area (the width shrinks and the height is still capped by the shorter line).
- Keep track of the maximum area found so far, along with the indices that produced it.

**Starter Code**:
```go
package main

import "fmt"

func maxArea(heights []int) (int, int, int) {
    // TODO: Use two pointers to find the maximum water container area
    // Return: maxArea, leftIndex, rightIndex
    return 0, 0, 0
}

func main() {
    heights := []int{1, 8, 6, 2, 5, 4, 8, 3, 7}
    area, left, right := maxArea(heights)
    fmt.Printf("Max area: %d\n", area)
    fmt.Printf("Between indices %d and %d (heights %d and %d)\n",
        left, right, heights[left], heights[right])
}
```