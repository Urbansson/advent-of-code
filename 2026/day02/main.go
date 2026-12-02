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
	s := 'r'

	fmt.Println("part 1: ", run(s, data))

	for i := 0; i < len(data); i++ {
		// Find longest move
		mi := findMove(s, data[i:]) + i
		mc := string(data[mi])
		// Splice action
		data = data[:mi] + data[mi+1:]
		data = data[:i] + string(mc) + data[i:]
	}

	fmt.Println("part 2: ", run(s, data))
}

func run(s rune, p string) int {
	d := 0
	for _, w := range p {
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
	return d
}

// returns index of instruction to move
func findMove(c rune, p string) int {
	pd := 0
	mi := 0
	pi := wm[c]
	for i, w := range p {
		d := 0
		ci := wm[w]
		if pi > ci {
			d = len(wm) - pi + ci
		} else if pi < ci {
			d = ci - pi
		} else {
			return i
		}
		if pd < d {
			pd = d
			mi = i
		}
	}
	return mi
}
