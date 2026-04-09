package main

import "fmt"

// 933. Number of Recent Calls
// Easy

func main() {
	recentCounter := Constructor()
	fmt.Println(recentCounter.Ping(1))
	fmt.Println(recentCounter.Ping(100))
	fmt.Println(recentCounter.Ping(3001))
	fmt.Println(recentCounter.Ping(3002))
}

type RecentCounter struct {
	requests []int
}

func Constructor() RecentCounter {
	return RecentCounter{
		requests: make([]int, 0),
	}
}

func (r *RecentCounter) Ping(t int) int {
	r.requests = append(r.requests, t)
	count := 0
	for i := len(r.requests) - 1; i >= 0; i-- {
		if r.requests[i] >= t-3000 {
			count++
		} else {
			break
		}
	}

	return count
}
