---
title: Hash Maps
slug: 04-hash-maps
difficulty: beginner
language: go
---

# Hash Maps

## Theory

A hash map (called a `map` in Go) is a built-in data structure that stores data as key-value pairs. Think of it like a dictionary: you look up a word (the key) to find its definition (the value). Each key in a map must be unique, and it maps to exactly one value. Hash maps provide extremely fast lookups — on average, finding a value by its key takes constant time O(1), regardless of how many items are stored.

In Go, maps are declared using the syntax `map[KeyType]ValueType`. You can create them using the `make` function or with a map literal. It is important to always initialize a map before using it, because the zero value of a map is `nil`, and writing to a `nil` map will cause a runtime panic.

```go
// Creating a map with make
ages := make(map[string]int)
ages["Alice"] = 30
ages["Bob"] = 25

// Creating a map with a literal
colors := map[string]string{
    "sky":   "blue",
    "grass": "green",
}
```

Go provides several useful operations for working with maps. You can check if a key exists using the two-value assignment form, delete entries with the built-in `delete` function, and iterate over all key-value pairs using a `for range` loop. When you access a key that doesn't exist, Go returns the zero value for that type (0 for int, "" for string, etc.).

```go
// Check if a key exists
value, exists := ages["Alice"]
if exists {
    fmt.Println("Alice is", value)
}

// Delete a key
delete(ages, "Bob")

// Iterate over a map
for key, val := range colors {
    fmt.Println(key, "is", val)
}
```

---

## Exercise 1: Phone Book

**Difficulty**: Easy

**Description**: Create a simple phone book using a map. Store the names and phone numbers listed below, then look up each person and print their contact info. If a person is not found, print a "not found" message.

```
+----------------+----------------+
|   Phone Book                    |
+----------------+----------------+
|  Name          |  Number        |
+----------------+----------------+
|  Alice         |  555-1234      |
|  Bob           |  555-5678      |
|  Charlie       |  555-9012      |
+----------------+----------------+

Lookup: Alice, Bob, Diana, Charlie
```

**Expected Output**:
```
Alice: 555-1234
Bob: 555-5678
Diana: not found
Charlie: 555-9012
```

**Hints**:
- Use `map[string]string` to store names as keys and phone numbers as values
- Use the two-value form `value, ok := myMap[key]` to check whether a key exists

**Starter Code**:
```go
package main

import "fmt"

func main() {
    // Create a map and add these contacts:
    // Alice -> 555-1234
    // Bob -> 555-5678
    // Charlie -> 555-9012

    // Look up each name in this slice and print the result
    lookups := []string{"Alice", "Bob", "Diana", "Charlie"}

    for _, name := range lookups {
        // If found, print "Name: Number"
        // If not found, print "Name: not found"
        _ = name // remove this line when you start
        fmt.Println() // replace this
    }
}
```

## Exercise 2: Word Frequency Counter

**Difficulty**: Medium

**Description**: Write a program that counts how many times each word appears in a given sentence, then prints the words and their counts in a specific order. This is a classic use case for hash maps — aggregating and counting occurrences.

```
Input sentence:
"the cat sat on the mat the cat"

Counting process:
+-------+-------+
| Word  | Count |
+-------+-------+
| the   |   3   |
| cat   |   2   |
| sat   |   1   |
| on    |   1   |
| mat   |   1   |
+-------+-------+
```

Print the results in the order specified by the `printOrder` slice provided in the starter code.

**Expected Output**:
```
Word frequencies:
cat: 2
mat: 1
on: 1
sat: 1
the: 3
Total unique words: 5
```

**Hints**:
- Use `strings.Fields()` to split the sentence into words
- Use a `map[string]int` to track counts; incrementing a missing key starts from 0 automatically
- Use the provided `printOrder` slice to control the output order

**Starter Code**:
```go
package main

import (
    "fmt"
    "strings"
)

func main() {
    sentence := "the cat sat on the mat the cat"

    // Split the sentence into words

    // Count the frequency of each word using a map

    // Print the results in this exact order
    printOrder := []string{"cat", "mat", "on", "sat", "the"}

    fmt.Println("Word frequencies:")
    _ = sentence // remove this line when you start
    _ = strings.Fields // remove this line when you start

    for _, word := range printOrder {
        // Print each word and its count
        _ = word // remove this line when you start
    }

    // Print the total number of unique words
    fmt.Println() // replace this
}
```

## Exercise 3: Student Grade Tracker

**Difficulty**: Hard

**Description**: Build a student grade tracker that stores multiple grades per student, then computes each student's average and determines their letter grade. Use a map where keys are student names and values are slices of integers (scores).

```
+----------+-------------------+---------+-------+
| Student  |      Grades       | Average | Grade |
+----------+-------------------+---------+-------+
| Alice    | 92, 88, 95, 90    |  91.25  |   A   |
| Bob      | 78, 82, 75, 80    |  78.75  |   C   |
| Charlie  | 95, 98, 100, 97   |  97.50  |   A   |
| Diana    | 60, 65, 70, 58    |  63.25  |   D   |
+----------+-------------------+---------+-------+

Letter grade scale:
  A: 90-100
  B: 80-89
  C: 70-79
  D: 60-69
  F: below 60
```

Print students in the order specified by the `printOrder` slice in the starter code.

**Expected Output**:
```
Student Grade Report:
Alice: Average = 91.25, Grade = A
Bob: Average = 78.75, Grade = C
Charlie: Average = 97.50, Grade = A
Diana: Average = 63.25, Grade = D
Class average: 82.69
```

**Hints**:
- Use `map[string][]int` to store a slice of grades for each student
- To compute the average, sum all grades and divide by the count; use `float64()` for the conversion
- Use `fmt.Sprintf("%.2f", avg)` or `fmt.Printf` with `%.2f` to format averages to two decimal places
- Build a helper function for converting a numeric average to a letter grade

**Starter Code**:
```go
package main

import "fmt"

func getLetterGrade(average float64) string {
    // Return "A" for 90+, "B" for 80+, "C" for 70+, "D" for 60+, "F" otherwise
    // YOUR CODE HERE
    return ""
}

func main() {
    // Create a map of student names to their grades (slices of int)
    grades := map[string][]int{
        "Alice":   {92, 88, 95, 90},
        "Bob":     {78, 82, 75, 80},
        "Charlie": {95, 98, 100, 97},
        "Diana":   {60, 65, 70, 58},
    }

    printOrder := []string{"Alice", "Bob", "Charlie", "Diana"}

    fmt.Println("Student Grade Report:")

    classTotal := 0.0
    studentCount := 0

    for _, name := range printOrder {
        scores := grades[name]
        // Calculate the average for this student
        // Print: "Name: Average = X.XX, Grade = Y"
        // Add to classTotal for the class average
        _ = scores // remove this line when you start
    }

    // Calculate and print the class average
    _ = classTotal    // remove this line when you start
    _ = studentCount  // remove this line when you start
}
```