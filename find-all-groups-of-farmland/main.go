package main

import "fmt"

func findFarmland(land [][]int) [][]int {
	m, n := len(land), len(land[0])
	ans := [][]int{}

	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {

			if land[i][j] == 0 {
				continue
			}

			// Check if this is the top-left corner
			if i > 0 && land[i-1][j] == 1 {
				continue
			}

			if j > 0 && land[i][j-1] == 1 {
				continue
			}

			// Find right boundary
			r, c := i, j

			for c < n && land[r][c] == 1 {
				c++
			}

			// Find bottom boundary
			for r < m && land[r][j] == 1 {
				r++
			}

			ans = append(ans, []int{i, j, r - 1, c - 1})
		}
	}

	return ans
}

func main() {
	land1 := [][]int{
		{1, 0, 0},
		{0, 1, 1},
		{0, 1, 1},
	}

	land2 := [][]int{
		{1, 1},
		{1, 1},
	}

	land3 := [][]int{
		{0},
	}

	fmt.Println("Example 1:", findFarmland(land1))
	fmt.Println("Example 2:", findFarmland(land2))
	fmt.Println("Example 3:", findFarmland(land3))
}
