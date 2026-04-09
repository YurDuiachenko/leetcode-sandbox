package main

import (
	"math"
)

// 2095. Delete the Middle Node of a Linked List
// Medium

func main() {

}

type ListNode struct {
	Val  int
	Next *ListNode
}

func deleteMiddle(head *ListNode) *ListNode {
	count := 0
	leaf := head
	for leaf.Next != nil {
		leaf = leaf.Next
		count++
	}

	if count == 0 {
		return nil
	}

	count = int(math.Ceil(float64(count) / 2.0))
	leaf = head
	for count != 0 {
		if count == 1 {
			leaf.Next.Val = 0
			leaf.Next = leaf.Next.Next
			break
		}
		leaf = leaf.Next
		count--
	}

	return head
}
