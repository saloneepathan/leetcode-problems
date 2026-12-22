package main

import (
	"fmt"
	"sort"
)

func minDeletion(s string, k int) int {
	freq := make([]int, 26)

	// Count frequency of each character
	for _, ch := range s {
		freq[ch-'a']++
	}

	// Collect non-zero frequencies
	counts := []int{}
	for _, f := range freq {
		if f > 0 {
			counts = append(counts, f)
		}
	}

	// No deletion needed
	if len(counts) <= k {
		return 0
	}

	// Sort frequencies in ascending order
	sort.Ints(counts)

	// Remove characters with minimum frequencies
	deletions := 0
	remove := len(counts) - k

	for i := 0; i < remove; i++ {
		deletions += counts[i]
	}

	return deletions
}

func main() {
	fmt.Println(minDeletion("abc", 2))   // Output: 1
	fmt.Println(minDeletion("aabb", 2))  // Output: 0
	fmt.Println(minDeletion("yyyzz", 1)) // Output: 2
}
