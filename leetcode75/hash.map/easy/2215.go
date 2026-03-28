package main

import (
	"fmt"
	"maps"
	"slices"
)

// 2215. Find the Difference of Two Arrays
// Easy

type void struct{}

func main() {
	fmt.Println(findDifference([]int{1, 2, 3}, []int{2, 4, 6}), "|",
		[][]int{{1, 3}, {4, 6}})
}

func findDifference(nums1 []int, nums2 []int) [][]int {
	set := make(map[int]void)
	for i := 0; i < len(nums1); i++ {
		set[nums1[i]] = void{}
	}

	set2 := make(map[int]void)
	for i := 0; i < len(nums2); i++ {
		set2[nums2[i]] = void{}
	}

	for s := range set {
		if _, ok := set2[s]; ok == true {
			delete(set2, s)
			delete(set, s)
		}
	}

	return [][]int{slices.Collect(maps.Keys(set2)), slices.Collect(maps.Keys(set))}
}
