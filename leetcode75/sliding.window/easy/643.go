package main

import "fmt"

// 643. Maximum Average Subarray I
// Easy

func main() {
	fmt.Println(findMaxAverage([]int{1, 12, -5, -6, 50, 3}, 4), 12.75000)
	fmt.Println(findMaxAverage([]int{5}, 1), 5.00000)
	fmt.Println(findMaxAverage([]int{0, 1, 1, 3, 3}, 4), 2.00000)
}

func findMaxAverage(nums []int, k int) float64 {
	S := 0
	for i := 0; i < k; i++ {
		S += nums[i]
	}
	av := float64(S) / float64(k)
	maxAv := float64(S) / float64(k)

	for i := 1; i <= len(nums)-k; i++ {
		S = S - nums[i-1] + nums[i+k-1]
		av = float64(S) / float64(k)
		if av > maxAv {
			maxAv = av
		}
	}

	return maxAv
}
