package main

import (
	"fmt"
	"sort"
)

type Activity struct {
	Start int
	End   int
}

func selectActivities(activities []Activity) (selected []Activity) {
	// TODO: Sort activities by end time
	// TODO: Greedily select non-overlapping activities
	sort.Slice(activities, func(i, j int) bool {
		return activities[i].End < activities[j].End
	})
	selected = append(selected, activities[0])
	for _, x := range activities[1:] {
		if x.Start >= selected[len(selected)-1].End {
			selected = append(selected, x)
		}
	}
	return
}

func main() {
	activities := []Activity{
		{1, 3},
		{2, 5},
		{0, 6},
		{5, 7},
		{8, 9},
		{5, 9},
	}

	selected := selectActivities(activities)
	fmt.Printf("Maximum activities: %d\n", len(selected))
	for _, a := range selected {
		fmt.Printf("Selected: (%d, %d)\n", a.Start, a.End)
	}
}
