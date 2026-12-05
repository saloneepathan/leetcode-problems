package main

import "fmt"

func resultingString(s string) string {
	st := []byte{}

	for i := 0; i < len(s); i++ {
		c := s[i]

		if len(st) > 0 {
			d := int(st[len(st)-1]) - int(c)

			if d < 0 {
				d = -d
			}

			if d == 1 || d == 25 {
				st = st[:len(st)-1]
				continue
			}
		}

		st = append(st, c)
	}

	return string(st)
}

func main() {
	s := "abc"

	result := resultingString(s)

	fmt.Println(result)
}