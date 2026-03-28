package main

import (
	"fmt"
	"maps"
	"slices"
)

// 1657. Determine if Two Strings Are Close
// Meduim

func main() {
	fmt.Println(closeStrings("cabbba", "abbccc"), true)
}

type voids struct{}

var em voids

func closeStrings(word1 string, word2 string) bool {
	word1Set := make(map[byte]int)
	word2Set := make(map[byte]int)
	for i := 0; i < len(word1); i++ {
		if _, exists := word1Set[word1[i]]; !exists {
			word1Set[word1[i]] = 1
		} else {
			word1Set[word1[i]] = word1Set[word1[i]] + 1
		}
	}

	for i := 0; i < len(word2); i++ {
		if _, exists := word2Set[word2[i]]; !exists {
			word2Set[word2[i]] = 1
		} else {
			word2Set[word2[i]] = word2Set[word2[i]] + 1
		}
	}

	d := slices.Collect(maps.Keys(word1Set))
	c := slices.Collect(maps.Keys(word2Set))
	slices.Sort(d)
	slices.Sort(c)

	if slices.Equal(d, c) {
		a := slices.Collect(maps.Values(word1Set))
		b := slices.Collect(maps.Values(word2Set))
		slices.Sort(a)
		slices.Sort(b)
		return slices.Equal(a, b)
	}

	return false
}
