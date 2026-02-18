package main

import "fmt"

func minWindowSubstring(s string, t string) (minWindow string) {
	minWindow = s
	// TODO: Build frequency map for t
	theirFrequency := map[byte]int{}
	for i := 0; i < len(t); i++ {
		theirFrequency[t[i]]++
	}

	if len(s) < len(t) {
		return ""
	}
	if len(s) == 0 {
		return ""
	}
	if len(s) == 1 {
		return s
	}
	// we can assume we have at minimum two chars to work with.
	left := -1
	right := 0
	ourFrequency := map[byte]int{}
	matched := 0
	for left < right && right < len(s) {
		if left == -1 {
			left = 0
		}
		c := s[right]
		if _, ok := theirFrequency[c]; ok {
			ourFrequency[c]++

			if ourFrequency[c] == theirFrequency[c] {
				matched++
			}
			if matched == len(theirFrequency) {
				// valid window
				for matched == len(theirFrequency) {
					if right-left+1 < len(minWindow) {
						minWindow = s[left : right+1]
					}

					if _, ok := theirFrequency[s[left]]; ok {
						ourFrequency[s[left]]--
						if ourFrequency[s[left]] < theirFrequency[s[left]] {
							matched--
						}
					}
					left++
				}
			}
		}
		right++
	}
	return
}

func main() {
	tests := []struct {
		s, t string
	}{
		{"ADOBECODEBANC", "ABC"},
		{"a", "a"},
		{"a", "aa"},
	}
	for _, tc := range tests {
		result := minWindowSubstring(tc.s, tc.t)
		fmt.Printf("s=%q, t=%q -> %q\n", tc.s, tc.t, result)
	}
}
