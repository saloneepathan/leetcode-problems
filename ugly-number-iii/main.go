package main

import (
	"fmt"
)

// 1201. Ugly Number III
func nthUglyNumber(n int, a int, b int, c int) int {
	// LCM of two numbers
	lcm := func(x, y int64) int64 {
		return x / gcd(x, y) * y
	}

	A := int64(a)
	B := int64(b)
	C := int64(c)

	ab := lcm(A, B)
	ac := lcm(A, C)
	bc := lcm(B, C)
	abc := lcm(ab, C)

	// Count how many ugly numbers are <= x.
	count := func(x int64) int64 {
		return x/A +
			x/B +
			x/C -
			x/ab -
			x/ac -
			x/bc +
			x/abc
	}

	// Binary search for the smallest x
	// such that there are at least n ugly numbers <= x.
	left := int64(1)
	right := int64(2e9)

	for left < right {
		mid := left + (right-left)/2

		if count(mid) >= int64(n) {
			right = mid
		} else {
			left = mid + 1
		}
	}

	return int(left)
}

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func main() {
	fmt.Println(nthUglyNumber(3, 2, 3, 5))   // 4
	fmt.Println(nthUglyNumber(4, 2, 3, 4))   // 6
	fmt.Println(nthUglyNumber(5, 2, 11, 13)) // 10
}
