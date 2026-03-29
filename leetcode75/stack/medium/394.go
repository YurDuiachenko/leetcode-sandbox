package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// 394. Decode String
// Medium

func main() {
	fmt.Println(decodeString("3[a2[c]]") == "accaccacc")
	fmt.Println(decodeString("2[abc]3[cd]ef") == "abcabccdcdcdef")
	fmt.Println(decodeString("11[c]") == "ccccccccccc")
	fmt.Println(decodeString("leetcode") == "leetcode")
	//fmt.Println(decodeString("100[leetcode]") == "leetcode")

}

func decodeString(s string) string {
	stack := []byte(s)
	buffer := make([]byte, 0)
	multiplier := make([]byte, 0)

	count := strings.Count(s, "[")
	if count == 0 {
		return string(stack)
	}

	i := len(stack) - 1
	for ; i >= 0; i-- {
		buffer = append(buffer, stack[i])
		stack = deleteLast(stack)
		if unicode.IsDigit(rune(last(buffer))) {
			how := string(last(buffer))
			buffer = deleteLast(buffer) // delete digit

			for unicode.IsDigit(rune(last(stack))) {
				how = string(last(stack)) + how
				stack = deleteLast(stack)
			}

			howMuch, _ := strconv.Atoi(string(how))
			buffer = deleteLast(buffer) // delete [

			for last(buffer) != ']' {
				// add to multiplier
				multiplier = append(multiplier, last(buffer))
				buffer = deleteLast(buffer)
			}
			buffer = deleteLast(buffer) // delete [
			multiplier = []byte(strings.Repeat(string(multiplier), howMuch))
			for j := len(multiplier) - 1; j >= 0; j-- {
				buffer = append(buffer, multiplier[j])
			}
			for j := len(buffer) - 1; j >= 0; j-- {
				stack = append(stack, buffer[j])
			}

			buffer = make([]byte, 0)
			multiplier = make([]byte, 0)
			i = len(stack)
			count--
			if count == 0 {
				break
			}
			continue
		}
	}

	return string(stack)
}

func deleteLast(buffer []byte) []byte {
	return slices.Delete(buffer, len(buffer)-1, len(buffer))
}

func last(buffer []byte) byte {
	if len(buffer) == 0 {
		return 0
	}
	return buffer[len(buffer)-1]
}
