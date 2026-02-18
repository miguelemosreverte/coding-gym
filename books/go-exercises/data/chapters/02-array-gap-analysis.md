---
title: Array Gap Analysis
slug: 02-array-gap-analysis
difficulty: beginner
language: go
---

# Array Gap Analysis

## Theory

Array gap analysis is a technique used to examine the differences (or "gaps") between consecutive elements in a sorted collection of numbers. By iterating through an array and computing the difference between each pair of adjacent elements, you can uncover patterns such as missing values, irregularities in sequences, or the largest jump between entries. This is a foundational skill in data processing and algorithm design.

In Go, arrays have a fixed size declared at compile time, while slices are dynamically-sized views into arrays. For gap analysis, slices are more practical because real-world data rarely has a predetermined length. The core operation is straightforward: loop from the second element to the last, and subtract the previous element from the current one.

```go
numbers := []int{2, 5, 8, 15, 20}
for i := 1; i < len(numbers); i++ {
    gap := numbers[i] - numbers[i-1]
    fmt.Printf("Gap between %d and %d: %d\n", numbers[i-1], numbers[i], gap)
}
```

Once you have the gaps, you can answer many useful questions: What is the largest gap? What is the average spacing? Are there any missing values in a sequence that should be continuous? You can also use gap analysis to detect outliers — a gap that is dramatically larger or smaller than the others may signal an error or an interesting data point.

```go
// Finding the maximum gap
maxGap := 0
for i := 1; i < len(numbers); i++ {
    gap := numbers[i] - numbers[i-1]
    if gap > maxGap {
        maxGap = gap
    }
}
fmt.Println("Maximum gap:", maxGap)
```

---

## Exercise 1: Find the Largest Gap

**Difficulty**: Easy

**Description**: You are given a sorted slice of integers representing daily temperature readings (in Celsius) recorded over several days. Write a program that finds the largest gap (difference) between any two consecutive readings and prints the result, including which two values produced that gap.

**Expected Output**:
```
Temperatures: [3 7 8 12 20 25]
Largest gap: 8
Between 12 and 20
```

**Hints**:
- Initialize your maximum gap to 0 and update it as you iterate.
- Keep track of the index where the maximum gap occurs so you can report the two values.

**Starter Code**:
```go
package main

import "fmt"

func main() {
    temperatures := []int{3, 7, 8, 12, 20, 25}
    fmt.Println("Temperatures:", temperatures)

    // TODO: Find the largest gap between consecutive temperatures
    // TODO: Print the largest gap and the two values that produced it
}
```

## Exercise 2: Detect Missing Numbers in a Sequence

**Difficulty**: Medium

**Description**: You are given a sorted slice of integers that should form a continuous sequence (each number should be exactly 1 more than the previous). Write a program that uses gap analysis to detect and list all missing numbers in the sequence. Print the range of the sequence, how many numbers are missing, and list each missing number.

**Expected Output**:
```
Sequence: [1 2 4 5 7 8 10 11 12 15]
Range: 1 to 15
Missing 5 number(s):
- 3
- 6
- 9
- 13
- 14
```

**Hints**:
- A gap of exactly 1 means no numbers are missing between those two elements.
- When the gap is greater than 1, all integers between the two elements are missing. Use an inner loop to enumerate them.
- The range starts at the first element and ends at the last element of the slice.

**Starter Code**:
```go
package main

import "fmt"

func main() {
    sequence := []int{1, 2, 4, 5, 7, 8, 10, 11, 12, 15}
    fmt.Println("Sequence:", sequence)

    // TODO: Determine and print the range (first to last element)
    // TODO: Find all missing numbers using gap analysis
    // TODO: Print the count of missing numbers and list each one
}
```

## Exercise 3: Gap Statistics Report

**Difficulty**: Hard

**Description**: You are given a sorted slice of integers representing the altitudes (in meters) of checkpoints along a hiking trail. Write a program that performs a full gap analysis and produces a statistics report. The report must include: the total number of gaps, the smallest gap and its position, the largest gap and its position, the total elevation change, the average gap (as a float rounded to two decimal places), and a classification of each gap as "flat" (gap <= 5), "moderate" (gap 6-20), or "steep" (gap > 20).

**Expected Output**:
```
Checkpoint altitudes: [100 108 115 140 145 148 200 210]
--- Gap Analysis Report ---
Total gaps: 7
Smallest gap: 3 (between checkpoint 5 and 6: 145 -> 148)
Largest gap: 52 (between checkpoint 6 and 7: 148 -> 200)
Total elevation change: 110
Average gap: 15.71
Gap classifications:
  Checkpoint 1 -> 2: 8 [moderate]
  Checkpoint 2 -> 3: 7 [moderate]
  Checkpoint 3 -> 4: 25 [steep]
  Checkpoint 4 -> 5: 5 [flat]
  Checkpoint 5 -> 6: 3 [flat]
  Checkpoint 6 -> 7: 52 [steep]
  Checkpoint 7 -> 8: 10 [moderate]
```

**Hints**:
- Use `fmt.Sprintf("%.2f", value)` to format the average to two decimal places.
- Track the index of both the minimum and maximum gaps as you iterate.
- Classify each gap using simple if-else conditions based on the thresholds: flat (<=5), moderate (6-20), steep (>20).
- Remember that checkpoint numbering in the output starts at 1, not 0.

**Starter Code**:
```go
package main

import "fmt"

func main() {
    altitudes := []int{100, 108, 115, 140, 145, 148, 200, 210}
    fmt.Println("Checkpoint altitudes:", altitudes)
    fmt.Println("--- Gap Analysis Report ---")

    // TODO: Calculate total number of gaps
    // TODO: Find the smallest and largest gaps with their positions
    // TODO: Calculate total elevation change and average gap
    // TODO: Print the summary statistics
    // TODO: Classify and print each gap as flat, moderate, or steep
}
```