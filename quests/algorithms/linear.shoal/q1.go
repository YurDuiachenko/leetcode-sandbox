package main

import "fmt"

// Q1. Concatenation of Array
// Easy

func main() {
	fmt.Println(getConcatenation([]int{1, 2, 1}), []int{1, 2, 1, 1, 2, 1})
}

func getConcatenation(nums []int) []int {
	ans := make([]int, len(nums)*2)
	for i := 0; i < len(nums); i++ {
		ans[i] = nums[i]
		ans[i+len(nums)] = nums[i]
	}
	return ans
}
