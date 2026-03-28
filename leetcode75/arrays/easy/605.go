package main

import "fmt"

// 605. Can Place Flowers
// Easy

func main() {
	flowerbed := []int{0, 0, 1, 0, 0}
	n := 2

	fmt.Println(canPlaceFlowers(flowerbed, n))
}

func canPlaceFlowers(flowerbed []int, n int) bool {
	if len(flowerbed) == 1 {
		if flowerbed[0] == 0 {
			flowerbed[0] = 1
			n--
		}
	}

	if len(flowerbed) == 2 {
		if flowerbed[0] == 0 && flowerbed[1] == 0 {
			flowerbed[0] = 1
			n--
		}
	}

	if len(flowerbed) >= 3 {
		lastIndexOfOne := 0

		for i := 0; i < len(flowerbed); i++ {

			if i <= len(flowerbed)-2 && i >= 1 {
				if flowerbed[i] == 0 && flowerbed[i+1] == 0 && flowerbed[i-1] == 0 {
					flowerbed[i] = 1
					n--
					fmt.Println(flowerbed, n, lastIndexOfOne, "тутт")
				}
			}

			if i == len(flowerbed)-1 && flowerbed[len(flowerbed)-3] == 1 && flowerbed[len(flowerbed)-1] == 0 {
				flowerbed[len(flowerbed)-1] = 1
				n--
				fmt.Println(flowerbed, n, lastIndexOfOne, "тута")
			}

			if flowerbed[i] == 1 {
				lastIndexOfOne = i
			}

			if lastIndexOfOne == 2 && flowerbed[0] == 0 && flowerbed[i] == 1 {
				lastIndexOfOne = i
				flowerbed[0] = 1
				n--
				fmt.Println(flowerbed, n, lastIndexOfOne, "тут")
			}
		}
	}

	if n <= 0 {
		return true
	}
	return false
}
