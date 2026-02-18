---
title: Greedy Algorithms
slug: 06-greedy-algorithms
difficulty: intermediate
language: go
---

# Greedy Algorithms

## Theory

Greedy algorithms build up a solution piece by piece, always choosing the next piece that offers the most immediate benefit. At each decision point, the algorithm makes the locally optimal choice with the hope that these local decisions lead to a globally optimal solution. Unlike dynamic programming, which considers all possible subproblems, greedy algorithms commit to a choice and never look back. This makes them efficient — often running in O(n log n) time due to sorting — but they only work correctly when the problem exhibits the **greedy-choice property** (a locally optimal choice is part of some globally optimal solution) and **optimal substructure** (an optimal solution contains optimal solutions to its subproblems).

Classic greedy problems include activity selection, fractional knapsack, Huffman encoding, and coin change (with certain denominations). The general pattern involves sorting the input by some criteria, then iterating through and greedily selecting or discarding elements. For example, in the activity selection problem, sorting by finish time and always picking the earliest-finishing compatible activity yields the maximum number of non-overlapping activities.

Here is a simple example in Go that demonstrates the greedy coin change approach for US denominations:

```go
package main

import "fmt"

func minCoins(amount int) []int {
    denominations := []int{25, 10, 5, 1}
    var result []int
    for _, coin := range denominations {
        for amount >= coin {
            result = append(result, coin)
            amount -= coin
        }
    }
    return result
}

func main() {
    coins := minCoins(63)
    fmt.Println("Coins for 63 cents:", coins)
}
```

A key skill when working with greedy algorithms is recognizing the correct sorting criterion. Sometimes you sort by start time, sometimes by end time, sometimes by ratio or weight. Choosing the wrong greedy criterion can produce incorrect results, so it is important to reason about why the greedy choice leads to optimality — or to verify with counterexamples when it does not.

```go
// A greedy selection pattern: sort, then iterate and pick
sort.Slice(items, func(i, j int) bool {
    return items[i].End < items[j].End // sort by finish time
})
selected := []Item{items[0]}
for i := 1; i < len(items); i++ {
    if items[i].Start >= selected[len(selected)-1].End {
        selected = append(selected, items[i])
    }
}
```

---

## Exercise 1: Activity Selection

**Difficulty**: Easy

**Description**: You are given a list of activities, each with a start time and an end time. Your goal is to select the maximum number of non-overlapping activities that a single person can attend.

The greedy strategy is: sort activities by their end time, then always pick the next activity whose start time is greater than or equal to the end time of the last selected activity.

```
Timeline visualization:

Activity A: |------|          (0 to 3)
Activity B:    |------|       (2 to 5)
Activity C:       |--|        (4 to 6)
Activity D:           |----| (6 to 8)
Activity E:     |----------|  (3 to 8)

Optimal selection: A, C, D  (3 non-overlapping activities)
```

Given these six activities:
- (1, 3), (2, 5), (0, 6), (5, 7), (8, 9), (5, 9)

Select the maximum number of non-overlapping activities, print how many were selected, and print each selected activity.

**Expected Output**:
```
Maximum activities: 3
Selected: (1, 3)
Selected: (5, 7)
Selected: (8, 9)
```

**Hints**:
- Sort activities by their end (finish) time in ascending order
- Keep track of the end time of the last selected activity
- An activity is compatible if its start time is >= the last selected activity's end time

**Starter Code**:
```go
package main

import (
	"fmt"
	"sort"
)

type Activity struct {
	Start int
	End   int
}

func selectActivities(activities []Activity) []Activity {
	// TODO: Sort activities by end time
	// TODO: Greedily select non-overlapping activities
	return nil
}

func main() {
	activities := []Activity{
		{1, 3},
		{2, 5},
		{0, 6},
		{5, 7},
		{8, 9},
		{5, 9},
	}

	selected := selectActivities(activities)
	fmt.Printf("Maximum activities: %d\n", len(selected))
	for _, a := range selected {
		fmt.Printf("Selected: (%d, %d)\n", a.Start, a.End)
	}
}
```

## Exercise 2: Fractional Knapsack

**Difficulty**: Medium

**Description**: You have a knapsack with a maximum weight capacity and a set of items, each with a weight and a value. Unlike the 0/1 knapsack problem, you can take fractions of items. Your goal is to maximize the total value in the knapsack.

The greedy strategy is: compute the value-to-weight ratio for each item, sort by this ratio in descending order, and greedily take as much of each item as possible.

```
Knapsack capacity: 50 units

Item:      Weight:   Value:   Ratio (v/w):
  A          10       60       6.00
  B          20       100      5.00
  C          30       120      4.00

Greedy picks:
  Take all of A  -> 10/50 used, value = 60
  Take all of B  -> 30/50 used, value = 160
  Take 20 of C   -> 50/50 used, value = 160 + 80 = 240
```

Given these items and a capacity of 50:
- Item 1: weight=10, value=60
- Item 2: weight=20, value=100
- Item 3: weight=30, value=120

Print each item taken (fully or fractionally) and the total maximum value with exactly two decimal places.

**Expected Output**:
```
Take 100.0% of item worth 60 (weight: 10)
Take 100.0% of item worth 100 (weight: 20)
Take 66.7% of item worth 120 (weight: 30)
Maximum value: 240.00
```

**Hints**:
- Calculate value/weight ratio for each item and sort in descending order
- For each item, take as much as the remaining capacity allows
- If you can take the whole item, take it; otherwise take a fraction
- Use floating-point arithmetic for the fractional part

**Starter Code**:
```go
package main

import (
	"fmt"
	"sort"
)

type Item struct {
	Weight int
	Value  int
}

func fractionalKnapsack(items []Item, capacity int) float64 {
	// TODO: Sort items by value-to-weight ratio (descending)
	// TODO: Greedily take items (fully or partially)
	// TODO: Print each item taken and return total value
	return 0.0
}

func main() {
	items := []Item{
		{10, 60},
		{20, 100},
		{30, 120},
	}
	capacity := 50

	maxValue := fractionalKnapsack(items, capacity)
	fmt.Printf("Maximum value: %.2f\n", maxValue)
}
```

## Exercise 3: Minimum Platforms at a Train Station

**Difficulty**: Hard

**Description**: Given arrival and departure times of trains at a station, find the minimum number of platforms required so that no train has to wait. A platform is freed only after the train departs, meaning if one train departs at time T and another arrives at time T, they need separate platforms.

```
Timeline of trains at the station:

Time:   900   940   950  1100  1120  1130  1200  1500  1800  1900  2000
         |---|                                                Train 1 (arr 900, dep 910)
               |-------------------------------|              Train 2 (arr 940, dep 1200)
                     |-----------------|                      Train 3 (arr 950, dep 1120)
                            |---------|                       Train 4 (arr 1100, dep 1130)
                                                |---------|   Train 5 (arr 1500, dep 1900)
                                                     |-----| Train 6 (arr 1800, dep 2000)

At time 950:  Trains 2 and 3 are present         -> 2 platforms
At time 1100: Trains 2, 3, and 4 are present     -> 3 platforms (peak!)
At time 1800: Trains 5 and 6 are present         -> 2 platforms
```

Given the following arrival and departure times:
- Arrivals:   [900, 940, 950, 1100, 1500, 1800]
- Departures: [910, 1200, 1120, 1130, 1900, 2000]

Find the minimum number of platforms needed and the peak time when the most platforms are in use.

The approach: sort both arrival and departure arrays independently, then use a two-pointer technique to simulate trains arriving and departing over time.

**Expected Output**:
```
Minimum platforms needed: 3
Peak time: 1100
```

**Hints**:
- Sort arrival times and departure times independently
- Use two pointers: one for arrivals, one for departures
- If the next event is an arrival, increment the platform count; if a departure, decrement
- When an arrival time is less than or equal to the current departure time, a new platform is needed (trains at the same time need separate platforms)
- Track the maximum platform count and the arrival time when that maximum was reached

**Starter Code**:
```go
package main

import (
	"fmt"
	"sort"
)

func minPlatforms(arrivals []int, departures []int) (int, int) {
	// TODO: Sort both arrays independently
	// TODO: Use two-pointer technique to find maximum overlap
	// TODO: Return minimum platforms needed and the peak arrival time
	return 0, 0
}

func main() {
	arrivals := []int{900, 940, 950, 1100, 1500, 1800}
	departures := []int{910, 1200, 1120, 1130, 1900, 2000}

	platforms, peakTime := minPlatforms(arrivals, departures)
	fmt.Printf("Minimum platforms needed: %d\n", platforms)
	fmt.Printf("Peak time: %d\n", peakTime)
}
```