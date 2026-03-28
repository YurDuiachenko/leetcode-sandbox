package main

import "fmt"

// 1207. Unique Number of Occurrences
// Easy

func main() {
	fmt.Println(uniqueOccurrences([]int{1, 2, 2, 1, 1, 3}), true)
	fmt.Println(uniqueOccurrences([]int{1, 2}), false)
}

type voided struct{}

var vo voided

func uniqueOccurrences(arr []int) bool {
	mapp := make(map[int]int)
	for a := range arr {
		if _, exists := mapp[arr[a]]; !exists {
			mapp[arr[a]] = 1
		} else {
			mapp[arr[a]] = mapp[arr[a]] + 1
		}
	}

	mapS := make(map[int]voided)
	for m := range mapp {
		if _, exists := mapS[mapp[m]]; !exists {
			mapS[mapp[m]] = vo
			continue
		} else {
			return false
		}
	}
	return true
}
