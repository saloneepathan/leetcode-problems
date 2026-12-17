
package main

import "fmt"

func longestArithmetic(nums []int) int {
	n := len(nums)

	if n <= 2 {
		return n
	}

	m := n - 1
	diff := make([]int, m)

	for i := 0; i < m; i++ {
		diff[i] = nums[i+1] - nums[i]
	}

	left := make([]int, m)
	right := make([]int, m)

	left[0] = 1
	maxRun := 1

	for i := 1; i < m; i++ {
		if diff[i] == diff[i-1] {
			left[i] = left[i-1] + 1
		} else {
			left[i] = 1
		}

		maxRun = max(maxRun, left[i])
	}

	right[m-1] = 1

	for i := m - 2; i >= 0; i-- {
		if diff[i] == diff[i+1] {
			right[i] = right[i+1] + 1
		} else {
			right[i] = 1
		}
	}

	ans := min(n, maxRun+2)

	for k := 1; k < n-1; k++ {
		numerator := nums[k+1] - nums[k-1]

		if numerator%2 != 0 {
			continue
		}

		d := numerator / 2

		l, r := 0, 0

		if k-2 >= 0 && diff[k-2] == d {
			l = left[k-2]
		}

		if k+1 < m && diff[k+1] == d {
			r = right[k+1]
		}

		ans = max(ans, l+r+3)
	}

	return ans
}

func main() {
	nums1 := []int{9, 7, 5, 10, 11}
	fmt.Println(longestArithmetic(nums1)) // 5

	nums2 := []int{1, 2, 6, 7}
	fmt.Println(longestArithmetic(nums2)) // 3
}
