package main

import "fmt"

func longestSubarray(nums []int) int {
	n := len(nums)
	ans, pre := 1, 0
	l := 0
	for l < n {
		r := l
		for r+1 < n && nums[r] <= nums[r+1] {
			r++
		}
		length := r - l + 1

		// Extend this run by replacing one neighbouring element
		if m := length + 1; m < n {
			if m > ans {
				ans = m
			}
		} else {
			if n > ans {
				ans = n
			}
		}

		// Merge with the previous run by fixing nums[l-1] or nums[l]
		if l > 0 && (pre == 1 || length == 1 || nums[l-2] <= nums[l] || nums[l-1] <= nums[l+1]) {
			if pre+length > ans {
				ans = pre + length
			}
		}

		pre = length
		l = r + 1
	}
	return ans
}

func main() {
	tests := []struct {
		nums []int
		want int
	}{
		{[]int{1, 2, 3, 1, 2}, 4},
		{[]int{2, 2, 2, 2, 2}, 5},
		{[]int{5}, 1},
		{[]int{3, 2}, 2},
		{[]int{1, 3, 2, 4}, 4},
		{[]int{5, 4, 3, 2, 1}, 2},
		{[]int{1, 2, 5, 3, 4, 5}, 6},
	}
	for _, tc := range tests {
		got := longestSubarray(tc.nums)
		status := "PASS"
		if got != tc.want {
			status = "FAIL"
		}
		fmt.Printf("%v -> %d (want %d) %s\n", tc.nums, got, tc.want, status)
	}
}