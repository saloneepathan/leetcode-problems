package main

import "fmt"

func minLights(lights []int) int {
	n := len(lights)
	diff := make([]int, n+1)

	for i, v := range lights {
		if v > 0 {
			diff[max(0, i-v)]++
			diff[min(n, i+v+1)]--
		}
	}

	diff[n]++

	isLit, segLen := 0, 0
	ans := 0

	for _, d := range diff {
		isLit += d

		if isLit > 0 {
			ans += (segLen + 2) / 3
			segLen = 0
		} else {
			segLen++
		}
	}

	return ans
}

func main() {
	tests := [][]int{
		{1, 0, 0, 0, 1},
		{0, 0, 0, 0, 0},
		{1, 1, 1, 1, 1},
		{2, 0, 0, 0, 2},
	}

	for _, lights := range tests {
		fmt.Printf("Lights: %v -> Minimum: %d\n",
			lights, minLights(lights))
	}
}