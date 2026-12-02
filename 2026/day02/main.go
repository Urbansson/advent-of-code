package main

import (
	"fmt"

	"github.com/Urbansson/advent-of-code/pkg/aoc"
)

// const wp = "roygbv"

var wm = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func main() {
	data := aoc.ReadStdin()
	d := 0
	s := 'r'
	for _, w := range data {
		pi := wm[s]
		ci := wm[w]
		if pi > ci {
			d += len(wm) - pi + ci

		} else if pi < ci {
			d += ci - pi
		} else {
			d += len(wm)
		}
		s = w
	}
	fmt.Println("distance: ", d)
}
