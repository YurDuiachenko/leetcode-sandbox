package main

import (
	"fmt"
	"strings"
)

// 151. Reverse Words in a String
// Medium

func main() {
	s := " asdasd df f"
	fmt.Println(reverseWords(s))
}

func reverseWords(s string) string {
	arr := make([]string, 0)
	s = strings.Trim(s, " ")
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] != ' ' {
			el, j := extractFrom(i, i, s)
			fmt.Println(el)
			arr = append(arr, el)
			i = j
		}
	}
	return strings.Join(arr, " ")
}

func extractFrom(j, i int, s string) (string, int) {
	for j >= 0 {
		if s[j] == ' ' || j == 0 {
			if j == 0 {
				return s[j : i+1], j
			}
			return s[j+1 : i+1], j
		}
		j--
	}
	return "", j
}
