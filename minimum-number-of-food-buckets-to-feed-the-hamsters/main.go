package main

import "fmt"

func minimumBuckets(hamsters string) int {
	n := len(hamsters)
	arr := []byte(hamsters)
	buckets := 0

	for i := 0; i < n; i++ {
		if arr[i] != 'H' {
			continue
		}

		// Already fed by a bucket on the left
		if i > 0 && arr[i-1] == 'B' {
			continue
		}

		// Place bucket on the right if possible
		if i+1 < n && arr[i+1] == '.' {
			arr[i+1] = 'B'
			buckets++
		} else if i > 0 && arr[i-1] == '.' {
			// Otherwise, place bucket on the left
			arr[i-1] = 'B'
			buckets++
		} else {
			// Cannot feed this hamster
			return -1
		}
	}

	return buckets
}

func main() {
	testCases := []string{
		"H..H",
		".H.H.",
		".HHH.",
		"H",
		"H.",
		".H",
		"HH",
		"H..H..H",
		"...",
	}

	for _, hamsters := range testCases {
		fmt.Printf("Input: %-10s Output: %d\n",
			hamsters, minimumBuckets(hamsters))
	}
}
