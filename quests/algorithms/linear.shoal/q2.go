package main

import "fmt"

// Q2. Shuffle the Array
// Easy

func main() {
	fmt.Println(shuffle([]int{2, 5, 1, 3, 4, 7}, 3),
		[]int{2, 3, 5, 4, 1, 7})
}

func shuffle(nums []int, n int) []int {
	ans := make([]int, len(nums))
	j := 0
	l := n
	for i := 0; i < len(nums); i++ {
		if i%2 == 0 {
			ans[i] = nums[j]
			j++
		} else {
			ans[i] = nums[l]
			l++
		}
	}
	return ans
}
