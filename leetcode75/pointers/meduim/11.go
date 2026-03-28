package main

import (
	"fmt"
)

// 11. Container With Most Water
// Medium

func main() {
	fmt.Println(maxArea([]int{3, 2, 1, 3}), 9)
	fmt.Println(maxArea([]int{1, 8, 6, 2, 5, 4, 8, 3, 7}), 49)
	fmt.Println(maxArea([]int{8, 7, 2, 1}), 7)
	//fmt.Println(maxArea([]int{1, 1, 3, 6, 7, 7, 7, 6, 2, 3, 1, 1}), 24)
	fmt.Println(maxArea([]int{3, 6, 1}), 3)
}

func maxArea(height []int) int {
	l := len(height)
	_, m := maxInArrayIndexed(height)
	//half := l/2 - 1
	half := m
	maxAmount := 0
	j, i := half, half
	J, I := 0, 0
	for i < l {
		I, maxAmount = findBiggerI(j, j, height, maxAmount)
		if I == -1 {
			J, maxAmount = findBiggerJ(i, i, height, maxAmount)
			if J == -1 {
				break
			} else {
				j = J
			}
		} else {
			i = I
			J, maxAmount = findBiggerJ(i, i, height, maxAmount)
			if J == -1 {
				continue
			} else {
				j = J
			}
		}
	}

	return maxAmount
}

func findBiggerI(j, i int, height []int, maxx int) (int, int) {
	for i < len(height) {
		a := amount(j, i, height)
		if a > maxx {
			return i, a
		}
		i++
	}
	return -1, maxx
}

func findBiggerJ(j, i int, height []int, maxx int) (int, int) {
	for j >= 0 {
		a := amount(j, i, height)
		if a > maxx {
			return j, a
		}
		j--
	}
	return -1, maxx
}

func amount(a, b int, height []int) int {
	return min(height[a], height[b]) * (b - a)
}

func maxInArrayIndexed(arr []int) (int, int) {
	maxn := arr[0]
	for i := 0; i < len(arr); i++ {
		if maxn < arr[i] {
			maxn = arr[i]
		}
	}

	index := 0
	for i := 0; i < len(arr); i++ {
		if maxn == arr[i] {
			index = i
		}
	}
	return maxn, index
}
