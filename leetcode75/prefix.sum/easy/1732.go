package main

import "fmt"

// 1732. Find the Highest Altitude
// Easy

func main() {
	fmt.Println(largestAltitude([]int{-5, 1, 5, 0, -7}))

}

func largestAltitude(gain []int) int {
	alt := 0
	maxSum := 0
	for i := 0; i < len(gain); i++ {
		alt += gain[i]
		maxSum = max(maxSum, alt)
	}

	return maxSum
}
