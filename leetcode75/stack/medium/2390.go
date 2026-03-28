package main

import (
	"fmt"
	"slices"
)

// 2390. Removing Stars From a String
// Medium

func main() {
	fmt.Println(removeStars("leet**cod*e"))
	fmt.Println(removeStars("erase*****"))
}

func removeStars(s string) string {
	stack := make([]byte, 0)
	for i := 0; i < len(s); i++ {
		if s[i] == '*' {
			stack = slices.Delete(stack, len(stack)-1, len(stack))
		} else {
			stack = append(stack, s[i])
		}
	}
	return string(stack)
}
