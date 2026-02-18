package main

import "fmt"

func insertStudent(names []string, scores []int, count int, newName string, newScore int) {
	// TODO: Find the correct position for the new student
	// The leaderboard is sorted in descending order by score
	// Use insertion sort logic: start from the end of the sorted portion
	// and shift elements right until you find the correct position

	pos := count
	// TODO: While pos > 0 and the new score should go before the element at pos-1,
	//       shift the element at pos-1 to pos (for both names and scores)
	//       then decrement pos

	for pos > 0 && newScore > scores[pos-1] {
		names[pos] = names[pos-1]
		scores[pos] = scores[pos-1]
		pos--
	}
	// TODO: Place the new student at position pos
	names[pos] = newName
	scores[pos] = newScore

	shifted := count - pos
	if shifted > 1 {
		shifted--
	}
	
	if count == 0 {
		fmt.Println("  Leaderboard: [" + newName + ":" + fmt.Sprint(newScore) + "]")
	} else {
		if shifted == 1 {
			fmt.Printf("  Inserted at rank %d (shifted %d student)\n", pos+1, shifted)
		} else {
			fmt.Printf("  Inserted at rank %d (shifted %d students)\n", pos+1, shifted)
		}
		// Print leaderboard
		fmt.Print("  Leaderboard: [")
		for i := 0; i <= count; i++ {
			if i > 0 {
				fmt.Print(" ")
			}
			fmt.Printf("%s:%d", names[i], scores[i])
		}
		fmt.Println("]")
	}
}

func main() {
	// Pre-allocate slices with enough capacity
	names := make([]string, 6)
	scores := make([]int, 6)

	students := []struct {
		name  string
		score int
	}{
		{"Alice", 85},
		{"Bob", 92},
		{"Charlie", 78},
		{"Diana", 90},
		{"Eve", 92},
		{"Frank", 65},
	}

	fmt.Println("=== Student Leaderboard ===")

	for i, s := range students {
		fmt.Printf("\nAdding %s (%d)...\n", s.name, s.score)
		insertStudent(names, scores, i, s.name, s.score)
	}

	fmt.Println("\n=== Final Leaderboard ===")
	medals := []string{"[GOLD]  ", "[SILVER]", "[BRONZE]"}
	for i := 0; i < len(students); i++ {
		if i < 3 {
			fmt.Printf("  %d. %s %-9s - %d pts\n", i+1, medals[i], names[i], scores[i])
		} else {
			fmt.Printf("  %d.          %-9s - %d pts\n", i+1, names[i], scores[i])
		}
	}
}
