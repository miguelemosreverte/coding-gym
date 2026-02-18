package main

import "fmt"

func main() {
    altitudes := []int{100, 108, 115, 140, 145, 148, 200, 210}

	type GapInfo struct { idx1, idx2, gap, from, to int }
	gaps := []GapInfo{}
	minGap := GapInfo{0,0, 1000, 0,1000}
	maxGap := GapInfo{}
	totalElevationChange := 0
	for i,_ := range altitudes {
		if i != len(altitudes) -1 {
			from := altitudes[i]
			to := altitudes[i + 1]
			gap := to - from
			totalElevationChange += gap 
			gapInfo := GapInfo{i, i+1, gap, from, to}
			gaps = append(gaps, gapInfo)
			if gap > maxGap.gap { maxGap = gapInfo }
			if gap < minGap.gap { minGap = gapInfo }
		}
	}

	averageGap := float64(totalElevationChange) / float64(len(gaps))

	fmt.Printf("Checkpoint altitudes: %v\n", altitudes)
	fmt.Printf("--- Gap Analysis Report ---\n")
	fmt.Printf("Total gaps: %d\n", len(gaps))
	fmt.Printf("Smallest gap: %d (between checkpoint %d and %d: %d -> %d)\n", minGap.gap, minGap.idx1 + 1, minGap.idx2 + 1, minGap.from, minGap.to)
	fmt.Printf("Largest gap: %d (between checkpoint %d and %d: %d -> %d)\n",  maxGap.gap, maxGap.idx1 + 1, maxGap.idx2 + 1, maxGap.from, maxGap.to)
	fmt.Printf("Total elevation change: %d\n", totalElevationChange)
	fmt.Printf("Average gap: %.2f\n", averageGap)
	fmt.Printf("Gap classifications:\n")
	for _, gap  := range gaps {
		classification := ""
		if gap.gap <= 5 { classification = "flat"}
		if gap.gap > 5 && gap.gap < 20 { classification = "moderate"}
		if gap.gap > 20 { classification = "steep"}
		fmt.Printf("  Checkpoint %d -> %d: %d [%s]\n", gap.idx1 + 1, gap.idx2 + 1, gap.gap, classification)
	}

	
}