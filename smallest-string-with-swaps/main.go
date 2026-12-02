package main

import (
	"fmt"
	"slices"
)

// 1202. Smallest String With Swaps

type DSU struct {
	parent, rank []int
}

func NewDSU(n int) *DSU {
	parent := make([]int, n)

	for i := range parent {
		parent[i] = i
	}

	return &DSU{
		parent: parent,
		rank:   make([]int, n),
	}
}

func (d *DSU) Find(x int) int {
	for d.parent[x] != x {
		d.parent[x] = d.parent[d.parent[x]]
		x = d.parent[x]
	}

	return x
}

func (d *DSU) Union(x, y int) {
	x, y = d.Find(x), d.Find(y)

	if x == y {
		return
	}

	if d.rank[x] < d.rank[y] {
		x, y = y, x
	}

	d.parent[y] = x

	if d.rank[x] == d.rank[y] {
		d.rank[x]++
	}
}

func smallestStringWithSwaps(s string, pairs [][]int) string {
	n := len(s)

	dsu := NewDSU(n)

	// Connect all indices that can be swapped.
	for _, pair := range pairs {
		dsu.Union(pair[0], pair[1])
	}

	// Find the root/component of every index.
	root := make([]int, n)

	// letters[root] contains all characters belonging
	// to that connected component.
	letters := make([][]byte, n)

	for i := range n {
		root[i] = dsu.Find(i)
		letters[root[i]] = append(letters[root[i]], s[i])
	}

	// Sort each component's characters.
	for _, chars := range letters {
		slices.Sort(chars)
		slices.Reverse(chars)
	}

	// Put the smallest available character at each index.
	result := make([]byte, n)

	for i, r := range root {
		last := len(letters[r]) - 1

		result[i] = letters[r][last]
		letters[r] = letters[r][:last]
	}

	return string(result)
}

func main() {
	s := "dcab"

	pairs := [][]int{
		{0, 3},
		{1, 2},
	}

	result := smallestStringWithSwaps(s, pairs)

	fmt.Println(result)
}