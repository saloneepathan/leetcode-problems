
package main

import "fmt"

func isPrefixString(s string, words []string) bool {
	i := 0
	n := len(s)

	for _, word := range words {
		for _, ch := range word {
			if i < n && byte(ch) == s[i] {
				i++
			} else {
				return false
			}
		}

		if i == n {
			return true
		}
	}

	return false
}

func main() {
	// Example 1
	s1 := "iloveleetcode"
	words1 := []string{"i", "love", "leetcode"}
	fmt.Println(isPrefixString(s1, words1)) // true

	// Example 2
	s2 := "iloveleetcode"
	words2 := []string{"apples", "i", "love", "leetcode"}
	fmt.Println(isPrefixString(s2, words2)) // false

	// Example 3
	s3 := "iloveleetcode"
	words3 := []string{"i", "love", "leetc", "ode"}
	fmt.Println(isPrefixString(s3, words3)) // true
}
