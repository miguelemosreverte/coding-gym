package main

import (
	"fmt"
	"strings"
)

func main() {
	sentence := "the cat sat on the mat the cat"

	// Split the sentence into words
	words := strings.Fields(sentence)

	// Count the frequency of each word using a map
	frequencies := make(map[string]int, len(words))
	for _, word := range words {
		frequencies[word]++
	}

	// Print the results in this exact order
	printOrder := []string{"cat", "mat", "on", "sat", "the"}

	fmt.Println("Word frequencies:")

	for _, word := range printOrder {
		fmt.Printf("%s: %d\n", word, frequencies[word])
	}

	// Print the total number of unique words
	fmt.Printf("Total unique words: %d\n", len(frequencies))
}
