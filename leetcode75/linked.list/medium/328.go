package main

import "fmt"

// 328. Odd Even Linked List
// Medium

func main() {

}

func oddEvenList(head *ListNode) *ListNode {
	leaf := head
	two := head.Next
	one := head
	count := 1
	for leaf.Next != nil {
		fmt.Println(leaf, leaf.Next.Val)
		if count%2 == 0 {
			two.Next = leaf.Next.Next
			two = two.Next
		} else {
			one.Next = leaf.Next.Next
			one = one.Next
		}
		leaf = leaf.Next
		count++
	}
	one.Next = two
	return one
}
