package main

import (
	"fmt"
)

// 2352. Equal Row and Column Pairs
// Medium

func main() {
	//fmt.Println(equalPairs([][]int{{3, 2, 1}, {1, 7, 6}, {2, 7, 7}}))
	fmt.Println(equalPairs([][]int{{3, 1, 2, 2}, {1, 4, 4, 5}, {2, 4, 2, 2}, {2, 4, 2, 2}}))
}

type point struct {
	x int
	y int
}

func equalPairs(grid [][]int) int {
	usages := make(map[int][]point)
	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid[i]); j++ {
			usages[grid[i][j]] = append(usages[grid[i][j]], point{i, j})
		}
	}

	fmt.Println(usages)

	//for u := range usages {
	//	for p := range usages[u] {
	//		if usages[u][p].y == 0 || usages[u][p].x != 0 {
	//
	//		}
	//	}
	//}
	return len(usages)
}
