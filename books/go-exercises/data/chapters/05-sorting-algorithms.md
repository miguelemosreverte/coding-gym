---
title: Sorting Algorithms
slug: 05-sorting-algorithms
difficulty: beginner
language: go
---

# Sorting Algorithms

## Theory

Sorting algorithms are fundamental building blocks in computer science. They take a collection of items and rearrange them into a specific order — most commonly ascending or descending. Understanding how sorting works helps you think about algorithm efficiency, and many real-world problems (searching, ranking, organizing data) depend on sorted collections. In Go, you can sort slices using loops and comparisons, which gives you direct control over how elements are rearranged.

The simplest sorting algorithms are **Bubble Sort**, **Selection Sort**, and **Insertion Sort**. While they are not the fastest for large datasets, they are easy to understand and implement, making them perfect for learning. Bubble Sort repeatedly steps through the list, compares adjacent elements, and swaps them if they are in the wrong order. Selection Sort finds the smallest element and moves it to the front. Insertion Sort builds a sorted portion of the list one element at a time, inserting each new element into its correct position.

Here is a simple example of swapping two elements in a Go slice, which is the core operation in most sorting algorithms:

```go
nums := []int{5, 3, 8, 1}
// Swap elements at index 0 and index 3
nums[0], nums[3] = nums[3], nums[0]
fmt.Println(nums) // [1 3 8 5]
```

You can iterate through a slice and compare elements using a basic `for` loop:

```go
nums := []int{4, 2, 7, 1}
for i := 0; i < len(nums)-1; i++ {
    if nums[i] > nums[i+1] {
        fmt.Printf("%d is greater than %d\n", nums[i], nums[i+1])
    }
}
```

As you progress, you will learn that more advanced algorithms like Merge Sort and Quick Sort are much faster for large datasets, but mastering the basics first gives you the intuition needed to understand those more complex approaches.

---

## Exercise 1: Bubble Sort a List of Temperatures

**Difficulty**: Easy

**Description**: You are given a slice of daily temperature readings (in degrees Celsius). Implement the **Bubble Sort** algorithm to sort them in ascending order. Bubble Sort works by repeatedly walking through the list, comparing adjacent pairs, and swapping them if they are out of order. After each full pass, the largest unsorted element "bubbles up" to its correct position.

```
Pass 1 visualization for [29, 15, 37, 22]:

  [29, 15, 37, 22]
    ^^  ^^            → 29 > 15, swap → [15, 29, 37, 22]
        ^^  ^^        → 29 < 37, no swap
            ^^  ^^    → 37 > 22, swap → [15, 29, 22, 37]
                                         37 is now in place ✓
```

Print the slice after each complete pass through the list, then print the final sorted result.

**Expected Output**:
```
Original: [29 15 37 22 10]
After pass 1: [15 29 22 10 37]
After pass 2: [15 22 10 29 37]
After pass 3: [15 10 22 29 37]
After pass 4: [10 15 22 29 37]
Sorted temperatures: [10 15 22 29 37]
```

**Hints**:
- Use two nested `for` loops: the outer loop tracks how many passes you have made, and the inner loop compares adjacent elements.
- On each pass, you only need to go up to `len(nums) - 1 - i` because the last `i` elements are already sorted.
- Use `fmt.Println` to print the slice — Go will format it as `[10 15 22 29 37]` automatically.

**Starter Code**:
```go
package main

import "fmt"

func bubbleSort(temps []int) {
	n := len(temps)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-1-i; j++ {
			// TODO: Compare temps[j] and temps[j+1]
			// If temps[j] is greater, swap them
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
```

## Exercise 2: Selection Sort a Product Inventory

**Difficulty**: Medium

**Description**: You work at a small warehouse and need to sort products by their price using **Selection Sort**. Selection Sort works by repeatedly finding the minimum element from the unsorted portion and placing it at the beginning.

```
Selection Sort visualization for [4, 2, 7, 1]:

  Step 1: Find min in [4, 2, 7, 1] → min is 1 at index 3
          Swap index 0 and 3 → [1, 2, 7, 4]
                                 ^-sorted-^

  Step 2: Find min in [2, 7, 4]   → min is 2 at index 1
          Already in place        → [1, 2, 7, 4]
                                 ^--sorted--^

  Step 3: Find min in [7, 4]      → min is 4 at index 3
          Swap index 2 and 3     → [1, 2, 4, 7]
                                 ^----sorted----^
```

You are given parallel slices for product names and prices. Sort both slices by price in ascending order (keeping names aligned with their prices). Print each step showing which product was selected, then print the final sorted inventory.

**Expected Output**:
```
=== Warehouse Inventory Sort ===
Unsorted: [{Keyboard $75.00} {Mouse $25.00} {Monitor $300.00} {Headset $50.00} {Webcam $40.00}]

Step 1: Selected Mouse ($25.00) -> position 1
Step 2: Selected Webcam ($40.00) -> position 2
Step 3: Selected Headset ($50.00) -> position 3
Step 4: Selected Keyboard ($75.00) -> position 4

Sorted inventory:
  1. Mouse      - $25.00
  2. Webcam     - $40.00
  3. Headset    - $50.00
  4. Keyboard   - $75.00
  5. Monitor    - $300.00
```

**Hints**:
- When you swap prices, you must also swap the corresponding names so they stay aligned.
- Use `fmt.Sprintf("$%.2f", price)` to format prices with two decimal places.
- The inner loop starts at `i + 1` and searches for the index of the minimum value in the remaining unsorted portion.
- Use `fmt.Printf("  %-10s", name)` with a width specifier to align the product names in the final output.

**Starter Code**:
```go
package main

import "fmt"

func selectionSortInventory(names []string, prices []float64) {
	n := len(prices)
	for i := 0; i < n-1; i++ {
		minIdx := i
		// TODO: Find the index of the minimum price in prices[i+1:]
		for j := i + 1; j < n; j++ {
			// Compare prices[j] with prices[minIdx]
		}

		// TODO: Swap both prices[i] with prices[minIdx]
		//       and names[i] with names[minIdx]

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
```

## Exercise 3: Insertion Sort for a Student Leaderboard

**Difficulty**: Hard

**Description**: You are building a student leaderboard system. Students are added one at a time, and the leaderboard must remain sorted after each insertion using **Insertion Sort**. Insertion Sort builds the final sorted list one element at a time by taking each new element and inserting it into its correct position among the already-sorted elements.

```
Insertion Sort visualization:

  Start:        [85]                      ← first element is trivially sorted
  Insert 92:    [85, 92]                  ← 92 > 85, stays in place
  Insert 78:    [78, 85, 92]              ← 78 shifts left past 85 and 92
  Insert 90:    [78, 85, 90, 92]          ← 90 shifts left past 92, stops before 85
  Insert 65:    [65, 78, 85, 90, 92]      ← 65 shifts all the way to the front

  Shifting detail for inserting 78 into [85, 92]:
    ┌─────────────────────────┐
    │ 85  92 [78]             │  key = 78
    │ 85  92  92              │  78 < 92, shift 92 right
    │ 85  85  92              │  78 < 85, shift 85 right
    │ 78  85  92              │  insert 78 at position 0
    └─────────────────────────┘
```

Sort students by score in **descending** order (highest first). When two students have the same score, the one who was added first should appear first (stable sort). Print the leaderboard state after each student is inserted, along with their rank. At the end, print the final leaderboard with rankings and a medal for the top 3.

**Expected Output**:
```
=== Student Leaderboard ===

Adding Alice (85)...
  Leaderboard: [Alice:85]

Adding Bob (92)...
  Inserted at rank 1 (shifted 1 student)
  Leaderboard: [Bob:92 Alice:85]

Adding Charlie (78)...
  Inserted at rank 3 (shifted 0 students)
  Leaderboard: [Bob:92 Alice:85 Charlie:78]

Adding Diana (90)...
  Inserted at rank 2 (shifted 1 student)
  Leaderboard: [Bob:92 Diana:90 Alice:85 Charlie:78]

Adding Eve (92)...
  Inserted at rank 2 (shifted 2 students)
  Leaderboard: [Bob:92 Eve:92 Diana:90 Alice:85 Charlie:78]

Adding Frank (65)...
  Inserted at rank 6 (shifted 0 students)
  Leaderboard: [Bob:92 Eve:92 Diana:90 Alice:85 Charlie:78 Frank:65]

=== Final Leaderboard ===
  1. [GOLD]   Bob       - 92 pts
  2. [SILVER] Eve       - 92 pts
  3. [BRONZE] Diana     - 90 pts
  4.          Alice     - 85 pts
  5.          Charlie   - 78 pts
  6.          Frank     - 65 pts
```

**Hints**:
- Sort in descending order by comparing with `>` instead of `<` when finding the insertion point.
- To keep the sort stable (equal scores keep their original order), use strict `>` — do not use `>=` when deciding whether to shift.
- The number of students shifted equals the difference between the end of the list and the final insertion position.
- Use parallel slices for names and scores, and remember to shift both when inserting.
- Build the leaderboard display string with a loop, formatting each entry as `Name:Score`.

**Starter Code**:
```go
package main

import "fmt"

func insertStudent(names []string, scores []int, count int, newName string, newScore int) {
	// TODO: Find the correct position for the new student
	// The leaderboard is sorted in descending order by score
	// Use insertion sort logic: start from the end of the sorted portion
	// and shift elements right until you find the correct position

	pos := count
	// TODO: While pos > 0 and the new score should go before the element at pos-1,
	//       shift the element at pos-1 to pos (for both names and scores)
	//       then decrement pos

	// TODO: Place the new student at position pos
	// names[pos] = newName
	// scores[pos] = newScore

	shifted := count - pos

	if count == 0 {
		fmt.Println("  Leaderboard: [" + newName + ":" + fmt.Sprint(newScore) + "]")
	} else {
		if shifted == 1 {
			fmt.Printf("  Inserted at rank %d (shifted %d student)\n", pos+1, shifted)
		} else {
			fmt.Printf("  Inserted at rank %d (shifted %d students)\n", pos+1, shifted)
		}
		// Print leaderboard
		fmt.Print("  Leaderboard: [")
		for i := 0; i <= count; i++ {
			if i > 0 {
				fmt.Print(" ")
			}
			fmt.Printf("%s:%d", names[i], scores[i])
		}
		fmt.Println("]")
	}
}

func main() {
	// Pre-allocate slices with enough capacity
	names := make([]string, 6)
	scores := make([]int, 6)

	students := []struct {
		name  string
		score int
	}{
		{"Alice", 85},
		{"Bob", 92},
		{"Charlie", 78},
		{"Diana", 90},
		{"Eve", 92},
		{"Frank", 65},
	}

	fmt.Println("=== Student Leaderboard ===")

	for i, s := range students {
		fmt.Printf("\nAdding %s (%d)...\n", s.name, s.score)
		insertStudent(names, scores, i, s.name, s.score)
	}

	fmt.Println("\n=== Final Leaderboard ===")
	medals := []string{"[GOLD]  ", "[SILVER]", "[BRONZE]"}
	for i := 0; i < len(students); i++ {
		if i < 3 {
			fmt.Printf("  %d. %s %-9s - %d pts\n", i+1, medals[i], names[i], scores[i])
		} else {
			fmt.Printf("  %d.          %-9s - %d pts\n", i+1, names[i], scores[i])
		}
	}
}
```