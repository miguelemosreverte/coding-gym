---
title: Variables and Types
slug: 01-variables-and-types
difficulty: beginner
language: go
---

# Variables and Types

## Theory

Go is a statically typed language, which means every variable has a specific type that is determined at compile time. Understanding how to declare and use variables is fundamental to writing Go programs.

There are several ways to declare variables in Go. The most common is the short variable declaration using `:=`, which lets Go infer the type automatically:

```go
name := "Alice"      // string
age := 30            // int
height := 5.9        // float64
isStudent := true     // bool
```

You can also use the `var` keyword for explicit declarations, which is useful when you need to specify a type or declare a variable without immediately assigning a value:

```go
var count int          // zero value: 0
var message string     // zero value: ""
var pi float64 = 3.14  // explicit type and value
```

Go has several basic types: `int`, `float64`, `string`, `bool`, `byte`, and `rune`. The `fmt` package provides functions like `Println`, `Printf`, and `Sprintf` for formatting and printing values. The `%T` verb in `Printf` prints a variable's type, which is helpful for learning.

---

## Exercise 1: Variable Declaration

**Difficulty**: Easy

**Description**: Declare variables for a person's name (string), age (int), and height in meters (float64). Print each variable on its own line using `fmt.Println`.

**Expected Output**:
```
Alice
30
1.75
```

**Hints**:
- Use the `:=` short declaration syntax
- `fmt.Println` automatically adds a newline

**Starter Code**:
```go
package main

import "fmt"

func main() {
	// Declare variables for name, age, and height
	// Then print each one using fmt.Println

	fmt.Println("Replace this with your code")
}
```

## Exercise 2: Type Conversion

**Difficulty**: Medium

**Description**: Declare an integer variable with value `42` and a float64 variable with value `3.14`. Convert the integer to float64, add them together, and print the result. Then convert the float64 sum back to an integer and print that too.

**Expected Output**:
```
Sum as float64: 45.14
Sum as int: 45
```

**Hints**:
- Use `float64(variableName)` to convert int to float64
- Use `int(variableName)` to convert float64 to int (truncates decimal)
- Use `fmt.Printf` with format verbs for formatted output

**Starter Code**:
```go
package main

import "fmt"

func main() {
	// Declare an int and a float64
	// Convert, add, and print the results

	fmt.Println("Replace this with your code")
}
```

## Exercise 3: Multiple Return Values and Formatting

**Difficulty**: Hard

**Description**: Write a function called `describe` that takes a string (name) and an int (age) and returns two values: a formatted greeting string and a bool indicating whether the person is an adult (age >= 18). Call the function from main and print both return values.

**Expected Output**:
```
Hello, Alice! You are 30 years old.
Adult: true
```

**Hints**:
- Functions can return multiple values: `func name(params) (type1, type2)`
- Use `fmt.Sprintf` to create formatted strings without printing them
- The comparison `age >= 18` returns a bool directly

**Starter Code**:
```go
package main

import "fmt"

// Define the describe function here

func main() {
	// Call describe with "Alice" and 30
	// Print the greeting and adult status

	fmt.Println("Replace this with your code")
}
```
