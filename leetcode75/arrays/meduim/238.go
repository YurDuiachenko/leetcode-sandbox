package main

import "fmt"

// 238. Product of Array Except Self
// Medium

func main() {
	nums := []int{1, 2, 3, 4, 5}
	fmt.Println(productExceptSelf(nums))
}

func productExceptSelf(nums []int) []int {
	numA := make([]int, len(nums))
	numZ := make([]int, len(nums))
	numZ[0] = nums[0]
	numA[len(nums)-1] = nums[len(nums)-1]

	for i := 1; i < len(nums); i++ {
		numZ[i] = numZ[i-1] * nums[i]
	}

	for i := len(nums) - 2; i >= 0; i-- {
		numA[i] = numA[i+1] * nums[i]
	}

	for i := 0; i < len(nums); i++ {
		if i == 0 {
			nums[i] = numA[i+1]
		} else if i == len(nums)-1 {
			nums[i] = numZ[i-1]
		} else {
			nums[i] = numZ[i-1] * numA[i+1]
		}
	}

	return nums
}
