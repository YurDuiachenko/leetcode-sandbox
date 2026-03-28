package main

import (
	"fmt"
)

// 443. String Compression
// Meduim

func main() {
	chars := []byte{'a', 'a', 'a', 'b', 'b', 'b', 'b', 'b', 'b', 'b', 'b', 'b', 'b', 'b', 'b'}
	fmt.Println(compress(chars))
}

func compress(chars []byte) int {
	cm := byte('~')
	count := 0
	for i := 0; i < len(chars); i++ {
		if cm != chars[i] {
			cm = chars[i]
			if i != 0 {
				chars[i-1] = byte(count)
			}
			continue
		}
		if cm == chars[i] {
			if chars[i-1] == cm {
				chars[i] = 0
				count = 2
			} else {
				chars[i] = 0
				count++
				if i == len(chars)-1 {
					chars[i] = byte(count)
				}
			}
		}
	}

	mc := byte(0)
	for i := len(chars) - 2; i >= 0; i-- {
		if chars[i] == 0 && chars[i-1] == 0 {
			mc = chars[i+1]
			chars[i-1] = mc
			chars[i+1] = 0
		}
	}

	count = 0
	for i := 0; i < len(chars)-1; i++ {
		if chars[i] == 0 {
			count++
			mc = chars[i+1]
			chars[i] = mc
			chars[i+1] = 0
		}
	}

	for i := 0; i < len(chars)-1; i++ {
		if chars[i] == 0 {
			return i
		}
	}
	return 0
}
