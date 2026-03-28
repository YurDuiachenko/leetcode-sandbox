package main

import "fmt"

// 1431. Kids With the Greatest Number of Candies
// Easy

func main() {
	candies := []int{2, 3, 5, 1, 3}
	extraCandies := 3

	fmt.Println(kidsWithCandies(candies, extraCandies))
}

func kidsWithCandies(candies []int, extraCandies int) []bool {
	bools := make([]bool, len(candies))

	maxi := 0
	for i := 0; i < len(candies); i++ {
		if candies[i] > maxi {
			maxi = candies[i]
		}
	}

	for i := 0; i < len(candies); i++ {
		if candies[i]+extraCandies >= maxi {
			bools[i] = true
		}
	}

	return bools
}
