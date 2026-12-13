package main

import "fmt"

func replaceDigits(s string) string {
	chars := []byte(s)

	for i := 1; i < len(chars); i += 2 {
		shift := chars[i] - '0'
		chars[i] = chars[i-1] + shift
	}

	return string(chars)
}

func main() {
	s1 := "a1c1e1"
	fmt.Println(replaceDigits(s1)) // abcdef

	s2 := "a1b2c3d4e"
	fmt.Println(replaceDigits(s2)) // abbdcfdhe
}