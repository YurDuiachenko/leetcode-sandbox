package main

import "fmt"

// 345. Reverse Vowels of a String
// Easy
// Done

func main() {
	s := "a.b,."
	fmt.Println(reverseVowels(s))
}

func reverseVowels(s string) string {
	// go from both direction and swap it
	o := []byte(s)
	j := len(o)
	for i := 0; i < j; i++ {
		if isVowel(o[i]) {
			j = lastVowelFrom(j-1, i, o)
			swap := o[i]
			o[i] = o[j]
			o[j] = swap
		}
	}
	return string(o)
}

func isVowel(c byte) bool {
	if byte('a') == c || byte('o') == c || byte('i') == c || byte('e') == c || byte('u') == c ||
		byte('A') == c || byte('O') == c || byte('I') == c || byte('E') == c || byte('U') == c {
		return true
	}
	return false
}

func lastVowelFrom(j int, i int, o []byte) int {
	for j >= i {
		if isVowel(o[j]) {
			return j
		}
		j--
	}
	return j
}
