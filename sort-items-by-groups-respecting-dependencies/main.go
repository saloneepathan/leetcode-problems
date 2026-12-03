package main

import (
	"fmt"
	"slices"
)

func sortItems(n int, m int, group []int, beforeItems [][]int) []int {
	for i, g := range group {
		if g < 0 {
			group[i] = m + i // an item without a group is its own group
		}
	}

	beforeGroups := make([][]int, m+n)

	// Build dependencies between groups.
	for i, g := range group {
		for _, j := range beforeItems[i] {
			if group[j] != g {
				beforeGroups[g] = append(beforeGroups[g], group[j])
			}
		}
	}

	// Topologically sort items and groups.
	items, groups := toposort(beforeItems), toposort(beforeGroups)

	if items == nil || groups == nil {
		return []int{}
	}

	// Assign each group its topological rank.
	rank := make([]int, m+n)
	for r, g := range groups {
		rank[g] = r
	}

	// Sort items according to their group's rank.
	// Stable sort keeps the original order of items within a group.
	slices.SortStableFunc(items, func(i, j int) int {
		return rank[group[i]] - rank[group[j]]
	})

	return items
}

func toposort(before [][]int) []int {
	after := make([][]int, len(before))
	need := make([]int, len(before))
	ready := []int{}

	// Build the reverse graph.
	for v, earlier := range before {
		need[v] = len(earlier)

		for _, u := range earlier {
			after[u] = append(after[u], v)
		}

		if need[v] == 0 {
			ready = append(ready, v)
		}
	}

	// Kahn's algorithm for topological sorting.
	for k := 0; k < len(ready); k {
		for _, v := range after[ready[k]] {
			need[v]--

			if need[v] == 0 {
				ready = append(ready, v)
			}
		}

		k++
	}

	// If not everything became ready, there is a cycle.
	if len(ready) < len(before) {
		return nil
	}

	return ready
}

func main() {
	n := 8
	m := 2

	group := []int{
		-1, -1, 1, 0,
		0, 1, 0, -1,
	}

	beforeItems := [][]int{
		{},
		{6},
		{5},
		{6},
		{3, 6},
		{},
		{},
		{},
	}

	result := sortItems(n, m, group, beforeItems)

	fmt.Println(result)
}