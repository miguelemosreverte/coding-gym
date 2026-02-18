package main

import "fmt"

func longestUniqueSubstring(s string) (maximumWindowSize int) {
	// TODO: Use a map to track the last index of each character
	lastSeen := map[byte]int{}
	// TODO: Expand right pointer, contract left when a repeat is found
	if len(s) == 0 {
		maximumWindowSize = 0
	}
	if len(s) == 1 {
		maximumWindowSize = 1
	}
	left := 0
	for right := 0; right < len(s); right++ {
		if idx, ok := lastSeen[s[right]]; ok {
			if idx+1 > left {
				left = idx + 1
			}
		}
		lastSeen[s[right]] = right
		if right-left+1 > maximumWindowSize {
			maximumWindowSize = right - left + 1
		}
	}
	// TODO: Track and return the maximum window size
	return
}

func main() {
	tests := []string{"abcabcbb", "bbbbb", "pwwkew"}
	for _, s := range tests {
		fmt.Printf("%q -> %d\n", s, longestUniqueSubstring(s))
	}
}
