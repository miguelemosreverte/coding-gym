package main

import (
	"fmt"
	"sort"
)

type Item struct {
	Weight int
	Value  int
}

func fractionalKnapsack(items []Item, capacity int) (totalValue float64) {

	/*
	The greedy strategy is: 
	compute the value-to-weight ratio for each item, 
	sort by this ratio in descending order, 
	and greedily take as much of each item as possible.
	*/
	
	sort.Slice(items, func(i, j int) bool {
		ratioI := float64(items[i].Value) / float64(items[i].Weight)
		ratioJ := float64(items[j].Value) / float64(items[j].Weight)
		return ratioI > ratioJ
	})

	totalWeight := 0.0
	for _, item := range items {
		if totalWeight < float64(capacity) {
			allowedWeight := float64(capacity) - totalWeight
			usedItemWeight := min(float64(item.Weight), allowedWeight)
			totalWeight += usedItemWeight
			usedItemRatio := (usedItemWeight / float64(item.Weight))
			totalValue += float64(item.Value) * usedItemRatio
			fmt.Printf("Take %.1f%% of item worth %d (weight: %d)\n", usedItemRatio*100.0, item.Value, item.Weight)
		} else {
			break
		}
	}

	return
}

func main() {
	items := []Item{
		{10, 60},
		{20, 100},
		{30, 120},
	}
	capacity := 50

	maxValue := fractionalKnapsack(items, capacity)
	fmt.Printf("Maximum value: %.2f\n", maxValue)
}
