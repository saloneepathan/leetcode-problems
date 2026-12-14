
package main

import "fmt"

func countPyramids(grid [][]int) int {
	m, n := len(grid), len(grid[0])

	f := make([][]int, m)
	for i := range f {
		f[i] = make([]int, n)
	}

	ans := 0

	// Upright pyramids
	for i := m - 1; i >= 0; i-- {
		for j := 0; j < n; j++ {
			if grid[i][j] == 0 {
				f[i][j] = -1
			} else if i == m-1 || j == 0 || j == n-1 {
				f[i][j] = 0
			} else {
				f[i][j] = min(
					min(f[i+1][j-1], f[i+1][j]),
					f[i+1][j+1],
				) + 1

				ans += f[i][j]
			}
		}
	}

	// Inverse pyramids
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if grid[i][j] == 0 {
				f[i][j] = -1
			} else if i == 0 || j == 0 || j == n-1 {
				f[i][j] = 0
			} else {
				f[i][j] = min(
					min(f[i-1][j-1], f[i-1][j]),
					f[i-1][j+1],
				) + 1

				ans += f[i][j]
			}
		}
	}

	return ans
}

func main() {
	grid1 := [][]int{
		{0, 1, 1, 0},
		{1, 1, 1, 1},
	}

	grid2 := [][]int{
		{1, 1, 1},
		{1, 1, 1},
	}

	grid3 := [][]int{
		{1, 1, 1, 1, 0},
		{1, 1, 1, 1, 1},
		{1, 1, 1, 1, 1},
		{0, 1, 0, 0, 1},
	}

	fmt.Println(countPyramids(grid1)) // Output: 2
	fmt.Println(countPyramids(grid2)) // Output: 2
	fmt.Println(countPyramids(grid3)) // Output: 13
}
