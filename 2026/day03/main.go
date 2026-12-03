package main

import (
	"fmt"

	"github.com/Urbansson/advent-of-code/pkg/aoc"
)

func main() {
	data := aoc.ReadStdin()
	lines := aoc.ExtractLines(data)
	grid := aoc.Grid[rune]{}

	for y, line := range lines {
		for x, v := range line {
			grid[aoc.XY{X: x, Y: y}] = v
		}
	}

	s := 0
	w := len(lines[0])
	grid.Walk(func(pos aoc.XY, value rune) bool {
		for i := 1; i <= w; i++ {
			s += checkSquare(pos, grid, i)
		}
		return true
	})
	fmt.Println(s)
}

func checkSquare(s aoc.XY, g aoc.Grid[rune], w int) int {
	start := g[s] == '#'
	if !start {
		return 0
	}
	c := 0
	for i := range w {
		psq1 := aoc.XY{
			X: s.X + w - i,
			Y: s.Y + i,
		}
		sq1 := g[psq1] == '#'
		psq2 := aoc.XY{
			X: psq1.X - i,
			Y: psq1.Y + w - i,
		}
		sq2 := g[psq2] == '#'
		psq3 := aoc.XY{
			X: psq2.X - w + i,
			Y: psq2.Y - i,
		}
		sq3 := g[psq3] == '#'
		if start && sq1 && sq2 && sq3 {
			c++
		}
	}
	return c
}
