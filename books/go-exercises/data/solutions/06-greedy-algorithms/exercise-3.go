package main

import (
	"fmt"
	"sort"
)

func minPlatforms(arrivals []int, departures []int) (int, int) {
	// TODO: Sort both arrays independently
	sort.Slice(arrivals, func(i, j int) bool { return arrivals[i] < arrivals[j] })
	sort.Slice(departures, func(i, j int) bool { return departures[i] < departures[j] })

	// TODO: Use two-pointer technique to find maximum overlap
	arrivalPointer := 0
	departurePointer := 0
	inPlace := 1
	maxInPlace := 0
	maxInPlaceTime := 0
	for arrivalPointer < len(arrivals) {
		if departures[departurePointer] > arrivals[arrivalPointer] {
			if inPlace > maxInPlace {
				maxInPlace = inPlace
				maxInPlaceTime = arrivals[arrivalPointer]
			}

			arrivalPointer++
			inPlace++
		} else {
			departurePointer++
			inPlace--
		}

	}
	// TODO: Return minimum platforms needed and the peak arrival time
	return maxInPlace, maxInPlaceTime
}

func main() {
	arrivals := []int{900, 940, 950, 1100, 1500, 1800}
	departures := []int{910, 1200, 1120, 1130, 1900, 2000}

	platforms, peakTime := minPlatforms(arrivals, departures)
	fmt.Printf("Minimum platforms needed: %d\n", platforms)
	fmt.Printf("Peak time: %d\n", peakTime)
}
