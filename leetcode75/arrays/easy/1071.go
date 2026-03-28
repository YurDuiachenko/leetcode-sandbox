package main

import "fmt"

// 1071. Greatest Common Divisor of Strings
// Easy

func main() {
	str1 := "AAAAAAAAA"
	str2 := "AAACCC"
	fmt.Println(gcdOfStrings(str1, str2))
}

func gcdOfStrings(str1 string, str2 string) string {
	if len(str1) < len(str2) {
		str1, str2 = str2, str1
	}

	pref := gcd(len(str1), len(str2))

	isPref := true
	for i := 0; i < len(str1); i = i + pref {
		if str2[:pref] != str1[i:i+pref] {
			isPref = false
		}
	}

	for i := 0; i < len(str2); i = i + pref {
		if str2[:pref] != str2[i:i+pref] {
			isPref = false
		}
	}

	if isPref {
		return str1[:pref]
	}
	return ""
}

func gcd(a, b int) int {
	for a != 0 && b != 0 {
		if a > b {
			a = a % b
		} else {
			b = b % a
		}
	}
	return a + b
}
