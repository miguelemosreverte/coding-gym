package main

import "fmt"

func getLetterGrade(average float64) string {
	// Return "A" for 90+, "B" for 80+, "C" for 70+, "D" for 60+, "F" otherwise
	if average >= 90 {
		return "A"
	}
	if average >= 80 {
		return "B"
	}
	if average >= 70 {
		return "C"
	}
	if average >= 60 {
		return "D"
	}
	return "F"
}

func main() {
	// Create a map of student names to their grades (slices of int)
	grades := map[string][]int{
		"Alice":   {92, 88, 95, 90},
		"Bob":     {78, 82, 75, 80},
		"Charlie": {95, 98, 100, 97},
		"Diana":   {60, 65, 70, 58},
	}

	printOrder := []string{"Alice", "Bob", "Charlie", "Diana"}

	fmt.Println("Student Grade Report:")

	classTotal := 0.0
	studentCount := 0

	for _, name := range printOrder {
		scores := grades[name]
		totalScore := 0
		for _, score := range scores {
			totalScore += score
		}
		avg := 0.0
		if float64(len(scores)) != 0 {
			avg = float64(totalScore) / float64(len(scores))
		}
		fmt.Printf("%s: Average = %.2f, Grade = %s\n", name, avg, getLetterGrade(avg))
		classTotal += float64(avg)
		studentCount++
	}

	fmt.Printf("Class average: %.2f\n", float64(classTotal)/float64(studentCount))
}
