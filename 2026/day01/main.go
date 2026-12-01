package main

import (
	"fmt"
	"math"

	"github.com/Urbansson/advent-of-code/pkg/aoc"
)

func main() {
	data := aoc.ReadStdin()
	ints := aoc.ExtractInts(data)

	counts := map[int]int{}
	for _, i := range ints {
		v, _ := counts[i]
		counts[i] = v + 1
	}

	max := []int{0, 0, 0}
	for i := range max {
		m := math.MaxInt64
		id := -1
		for k, v := range counts {
			if m > v {
				m = v
				id = k
			}
		}
		delete(counts, id)
		max[i] = id
		m = 0
		id = 0
	}

	fmt.Println(max, sum(max))
}

func sum(n []int) int {
	result := 1
	for i := 0; i < len(n); i++ {
		result *= n[i]
	}
	return result
}
