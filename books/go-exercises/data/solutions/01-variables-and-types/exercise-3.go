package main

import "fmt"

// Define the describe function here
func describe(name string, age int) (greeting string, isAdult bool) {
	greeting = fmt.Sprintf("Hello, %s! You are %d years old.", name, age)
	isAdult = age >= 18
	return
}

func main() {
	// Call describe with "Alice" and 30
	// Print the greeting and adult status
	greeting, isAdult := describe("Alice", 30)
	fmt.Printf("%s\nAdult: %t\n", greeting, isAdult)
}