package main

import "fmt"

func toggleLightBulbs(bulbs []int) []int {
	on := make([]bool, 101)

	for _, bulb := range bulbs {
		on[bulb] = !on[bulb]
	}

	ans := []int{}

	for i := 1; i <= 100; i++ {
		if on[i] {
			ans = append(ans, i)
		}
	}

	return ans
}

func main() {
	bulbs := []int{10, 30, 20, 10}

	result := toggleLightBulbs(bulbs)

	fmt.Println(result)
}