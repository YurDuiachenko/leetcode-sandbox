package main

import "fmt"

// 1679. Max Number of K-Sum Pairs
// Meduim

func main() {
	fmt.Println(maxOperations([]int{1, 2, 3, 4}, 5), 2)
	fmt.Println(maxOperations([]int{3, 5, 1, 5}, 2), 0)
	fmt.Println(maxOperations([]int{63, 10, 28, 31, 90, 53, 75, 77, 72, 47, 45, 6, 49, 13, 77, 61, 68, 43, 33, 1, 14, 62, 55, 55, 38, 54, 8, 79, 89, 14, 50, 68, 85, 12, 42, 57, 4, 67, 75, 6, 71, 8, 61, 26, 11, 20, 22, 3, 70, 52, 82, 70, 67, 18, 66, 79, 84, 51, 78, 23, 19, 84, 46, 61, 63, 73, 80, 61, 15, 12, 58, 3, 21, 66, 42, 55, 7, 58, 85, 60, 23, 69, 41, 61, 35, 64, 58, 84, 61, 77, 45, 14, 1, 38, 4, 8, 42, 16, 79, 60, 80, 39, 67, 10, 24, 15, 6, 37, 68, 76, 30, 53, 63, 87, 11, 71, 86, 82, 77, 76, 37, 21, 85, 7, 75, 83, 80, 8, 19, 25, 11, 10, 41, 66, 70, 14, 23, 74, 33, 76, 35, 89, 68, 85, 83, 57, 6, 72, 34, 21, 57, 72, 79, 29, 65, 3, 67, 8, 24, 24, 18, 26, 27, 68, 78, 64, 57, 55, 68, 28, 9, 11, 38, 45, 61, 37, 81, 89, 38, 43, 45, 26, 84, 62, 22, 37, 51, 15, 30, 67, 75, 24, 66, 40, 81, 74, 48, 43, 78, 14, 33, 19, 73, 5, 1, 2, 53, 29, 49, 73, 23, 5},
		59), 42)

}

func maxOperations(nums []int, k int) int {
	l, r := 0, len(nums)-1
	count := 0
	for l <= r {
		if nums[l] >= k {
			l++
			continue
		}
		if nums[r] >= k {
			l--
			continue
		}
		if nums[l]+nums[r] == k {
			l, r, count = do(l, r, count, nums)
		} else {
			for i := l; i <= r; i++ {
				if nums[i]+nums[r] == k {
					swap(l, i, nums)
					l, r, count = do(l, r, count, nums)
					continue
				}
			}
			l++
		}
	}
	return count
}

func swap(a, b int, nums []int) {
	nums[a], nums[b] = nums[b], nums[a]
}

func do(l, r, count int, nums []int) (int, int, int) {
	l, r = l+1, r-1
	lVal, rVal := nums[l], nums[r]
	lCount, rCount := 0, 0
	for i := l; i <= r; i++ {
		fmt.Println(i)
		if nums[i] == lVal {
			lCount++
			swap(l, i, nums)
			l++
		}
		if nums[i] == rVal {
			rCount++
			swap(r, i, nums)
			r--
		}
	}
	return l, r, count + min(lVal, rVal)
}
