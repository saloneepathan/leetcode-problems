package main

import "fmt"

func matchReplacement(s string, sub string, mappings [][]byte) bool {
	// Build replacement map
	mp := make(map[byte]map[byte]bool)

	for _, mapping := range mappings {
		oldChar := mapping[0]
		newChar := mapping[1]

		if mp[oldChar] == nil {
			mp[oldChar] = make(map[byte]bool)
		}

		mp[oldChar][newChar] = true
	}

	n := len(s)
	m := len(sub)

	// Check every possible substring
	for i := 0; i <= n-m; i++ {
		match := true

		for j := 0; j < m; j++ {
			// Characters already match
			if s[i+j] == sub[j] {
				continue
			}

			// Check if replacement is allowed
			if !mp[sub[j]][s[i+j]] {
				match = false
				break
			}
		}

		if match {
			return true
		}
	}

	return false
}

func main() {
	// Example 1
	s1 := "fool3e7bar"
	sub1 := "leet"
	mappings1 := [][]byte{
		{'e', '3'},
		{'t', '7'},
		{'t', '8'},
	}

	fmt.Println(matchReplacement(s1, sub1, mappings1)) // true

	// Example 2
	s2 := "fooleetbar"
	sub2 := "f00l"
	mappings2 := [][]byte{
		{'o', '0'},
	}

	fmt.Println(matchReplacement(s2, sub2, mappings2)) // false

	// Example 3
	s3 := "Fool33tbaR"
	sub3 := "leetd"
	mappings3 := [][]byte{
		{'e', '3'},
		{'t', '7'},
		{'t', '8'},
		{'d', 'b'},
		{'p', 'b'},
	}

	fmt.Println(matchReplacement(s3, sub3, mappings3)) // true
}
