package main

import "fmt"

func maxArea(heights []int) (maxArea int, leftIndex int, rightIndex int) {
    // TODO: Use two pointers to find the maximum water container area
    // Return: maxArea, leftIndex, rightIndex

	type GapInfo struct {
		area int 
		minHeight int 
		leftIndex int 
		rightIndex int
	}

	left := 0
	right := len(heights)-1
	highestGapInfo := GapInfo{0,0,0,0}
	for left < right {
		l := heights[left]
		r := heights[right]
		minHeight := min(l,r)
		area := min(l, r) * (right - left)
		if area > highestGapInfo.area {
			highestGapInfo = GapInfo{area,minHeight,left, right}
		}
		if (l > r) { right-- } else { left++ }
	}
	maxArea = highestGapInfo.area
	leftIndex = highestGapInfo.leftIndex
	rightIndex = highestGapInfo.rightIndex
    return
}

func main() {
    heights := []int{1, 8, 6, 2, 5, 4, 8, 3, 7}
    area, left, right := maxArea(heights)
    fmt.Printf("Max area: %d\n", area)
    fmt.Printf("Between indices %d and %d (heights %d and %d)\n",
        left, right, heights[left], heights[right])
}