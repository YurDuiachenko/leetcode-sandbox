package main

import "fmt"

// 283. Move Zeroes
// Easy

func main() {
	nums := []int{2, 1}
	//0, 1, 0, 3, 12
	//1, 0, 0, 3, 12
	//0, 1, 0, 3, 12
	moveZeroes(nums)
	fmt.Println(nums)
}

func moveZeroes(nums []int) {
	for i := 0; i < len(nums); i++ {
		if nums[i] != 0 {
			j := find(i, nums)
			if j == -1 {
				continue
			}
			save := nums[i]
			nums[i] = nums[j]
			nums[j] = save
		}
	}
}

func find(j int, nums []int) int {
	i := 0
	for i <= j {
		if nums[i] == 0 {
			return i
		}
		i++
	}
	return -1
}
