package main

import "fmt"

func findPairSum(nums []int, target int) {
	left, right := 0, len(nums)-1
	for left < right {
		x := nums[left]
		y := nums[right]
		sum := x + y
		if sum == target { 
			fmt.Printf("Pair found: %d + %d = %d\n", x, y, target)
			return
		}
		if sum > target {
			right--
		} else {
			left++
		}
	}
}

func main() {
    nums := []int{1, 3, 5, 7, 11, 14, 20}
    target := 18
    findPairSum(nums, target)
}