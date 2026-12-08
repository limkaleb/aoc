package main

import (
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
)

func counter(s string) map[int]int {
	counts := make(map[int]int, 64)
	n, include := 0, false
	for i := 0; i < len(s); i++ {
		if c := s[i]; c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
			include = true
		} else if include {
			counts[n]++
			n, include = 0, false
		}
	}
	if include {
		counts[n]++
	}
	return counts
}

func process(input string) {
	resMap := counter(input)
	// fmt.Println(resMap)

	// sort
	keys := slices.SortedFunc(maps.Keys(resMap), func(a, b int) int {
		if c := cmp.Compare(resMap[b], resMap[a]); c != 0 { //descending
			return c
		}
		return cmp.Compare(a, b)
	})

	top := keys[:min(3, len(keys))]
	fmt.Println("toppp: ", top)
	res := product(top)
	fmt.Println("Result: ", res)
}

func product(nums []int) int {
	p := 1
	for _, n := range nums {
		p *= n
	}
	return p
}

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	// fmt.Println(input)
	process(string(input))
}
