package main

import "fmt"

// 1456. Maximum Number of Vowels in a Substring of Given Length
// Medium

func main() {
	fmt.Println(maxVowels("abciiidef", 3))
}

func maxVowels(s string, k int) int {
	S := 0
	for i := 0; i < k; i++ {
		if isVowel(s[i]) {
			S++
		}
	}
	maxAv := S

	for i := 1; i <= len(s)-k; i++ {
		if isVowel(s[i+k-1]) {
			S++
		}
		if isVowel(s[i-1]) {
			S--
		}
		if S > maxAv {
			maxAv = S
		}
	}
	return maxAv
}

func isVowel(s byte) bool {
	return s == 'a' || s == 'e' || s == 'i' || s == 'o' || s == 'u' || s == 'A' || s == 'E' || s == 'I' || s == 'O' || s == 'U'
}
