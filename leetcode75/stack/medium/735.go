package main

import (
	"fmt"
	"math"
	"slices"
)

// 735. Asteroid Collision
// Easy

func main() {
	fmt.Println(asteroidCollision([]int{3, 5, -6, 2, -1, 4}))
	fmt.Println(asteroidCollision([]int{8, -8}))
	fmt.Println(asteroidCollision([]int{10, 2, -5}))
	fmt.Println(asteroidCollision([]int{-2, -1, 1, 2}))
	fmt.Println(asteroidCollision([]int{-2, -2, 1, -2}))
	fmt.Println(asteroidCollision([]int{-2, -1, 1, -2}))
}

func asteroidCollision(asteroids []int) []int {
	stack := make([]int, 0)
	stack = append(stack, asteroids[0])
	for i := 1; i < len(asteroids); i++ {
		if len(stack) != 0 && asteroids[i] < 0 && stack[len(stack)-1] > 0 {
			if len(stack) != 0 && asteroids[i] < 0 && len(stack) != 0 && math.Abs(float64(asteroids[i])) > math.Abs(float64(stack[len(stack)-1])) {
				for len(stack) != 0 && asteroids[i] < 0 && len(stack) != 0 && math.Abs(float64(asteroids[i])) > math.Abs(float64(stack[len(stack)-1])) {
					stack = slices.Delete(stack, len(stack)-1, len(stack))
				}
			}
			if len(stack) != 0 && asteroids[i] < 0 && stack[len(stack)-1] > 0 && len(stack) != 0 && math.Abs(float64(asteroids[i])) == math.Abs(float64(stack[len(stack)-1])) {
				stack = slices.Delete(stack, len(stack)-1, len(stack))
				continue
			}
			if len(stack) != 0 && asteroids[i] < 0 && stack[len(stack)-1] > 0 && len(stack) != 0 && math.Abs(float64(asteroids[i])) < math.Abs(float64(stack[len(stack)-1])) {
				continue
			}
		}

		stack = append(stack, asteroids[i])
	}
	return stack
}
