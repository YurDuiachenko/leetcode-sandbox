package main

import (
	"fmt"
)

//1004. Max Consecutive Ones III
// Medium

func main() {
	fmt.Println(longestOnes([]int{1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 0}, 2), 6)
	fmt.Println(longestOnes([]int{0, 0, 1, 1, 0, 0, 1, 1, 1, 0, 1, 1, 0, 0, 0, 1, 1, 1, 1}, 3), 10)
	fmt.Println(longestOnes([]int{0, 0, 1, 1, 1, 0, 0}, 0), 3)
	fmt.Println(longestOnes([]int{0, 0, 0, 0}, 0), 0)
	fmt.Println(longestOnes([]int{0, 0, 0, 1}, 4), 4)
	fmt.Println(longestOnes([]int{0, 0, 1, 1}, 1), 3)
	fmt.Println(longestOnes([]int{0, 0, 0, 0, 1}, 3), 4)
}

func longestOnes(nums []int, k int) int {
	t := 0
	zeroCount := 0
	for i := 0; i <= len(nums)-t; i++ {
		l := t
		//fmt.Println(i, t)
		for l < len(nums)-1 {
			fmt.Println(nums[0:i], nums[i:i+l], nums[i+l:len(nums)], zeroCount)
			if nums[i+l] == 0 {
				if zeroCount+1 > k {
					break
				}
				zeroCount++
			}
			l++
		}
		t = l
		if i != 0 && nums[i-1] == 0 {
			zeroCount--
		}
		fmt.Println(nums[0:i], nums[i:i+t], nums[i+t:len(nums)], zeroCount)
	}
	return t
}
