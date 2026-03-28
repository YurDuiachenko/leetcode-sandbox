package main

import "fmt"

// 392. Is Subsequence
// Easy

func main() {
	s, t := "", "ahbgdc"
	fmt.Println(isSubsequence(s, t))
}

func isSubsequence(s string, t string) bool {
	if ensureShortIsFirst(s, t) {
		return false
	}

	count := 0
	j := 0
	for i := 0; i < len(s); i++ {
		j, count = findC(j, count, s[i], t)
		j++
		if j == -1 {
			return false
		}
	}
	if count != len(s) {
		return false
	}
	return true
}

func ensureShortIsFirst(s, t string) bool {
	if len(s) > len(t) {
		return true
	}
	return false
}

func findC(j, count int, c byte, t string) (int, int) {
	for i := j; i < len(t); i++ {
		if c == t[i] {
			count++
			fmt.Println(count)
			return i, count
		}
	}
	return -1, count
}
