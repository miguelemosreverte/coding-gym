package main

import (
    "fmt"
)

func reverseWord(word string) string {
    // TODO: Convert word to a byte slice, then use two pointers to reverse it
    // Return the reversed word as a string
    chars := []byte(word)
	left := 0
	right := len(word) - 1
	for left < right {
		l := chars[left]
		chars[left] = chars[right]
		chars[right] = l
		left++
		right--
	}
    return string(chars)
}

func reverseWords(sentence string) string {
    // TODO: Split the sentence into words, reverse each word, and join them back
	words := []string{}
	currentWord := ""
	for _, char := range sentence {
		if char == ' ' && currentWord != "" { 
			words = append(words, currentWord)
			currentWord = ""
		} else {
			currentWord = currentWord + string(char) 
		}
	}
	if currentWord != "" { words = append(words, currentWord)}

	finalSentence := ""
	for _,word := range words {
		if finalSentence == "" {
			finalSentence = reverseWord(word)
		} else {
			finalSentence = finalSentence + " " + reverseWord(word)
		}
	}
	
    return finalSentence
}

func main() {
    sentence := "hello world golang is fun"
    fmt.Println(reverseWords(sentence))
}