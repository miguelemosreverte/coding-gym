package main

import "fmt"

func main() {
	// Create a map and add these contacts:
	// Alice -> 555-1234
	// Bob -> 555-5678
	// Charlie -> 555-9012

	// Look up each name in this slice and print the result
	lookups := []string{"Alice", "Bob", "Diana", "Charlie"}
	contactNumbers := map[string]string{
		"Alice":   "555-1234",
		"Bob":     "555-5678",
		"Charlie": "555-9012",
	}

	for _, name := range lookups {
		// If found, print "Name: Number"
		// If not found, print "Name: not found"
		if number, exists := contactNumbers[name]; exists {
			fmt.Printf("%s: %s\n", name, number)
		} else {
			fmt.Printf("%s: not found\n", name)
		}
	}
}
