package main

import (
	"fmt"

	"github.com/Urbansson/advent-of-code/pkg/aoc"
)

func main() {
	data := aoc.ReadStdin()
	lines := aoc.ExtractLines(data)
	grid := aoc.Grid[rune]{}

	w := len(lines[0])
	for y, line := range lines {
		for x, v := range line {
			grid[aoc.XY{X: x, Y: y}] = v
		}
	}

	s := 0
	grid.Walk(func(pos aoc.XY, value rune) bool {
		for i := 1; i <= w; i++ {
			if checkSquare(pos, grid, i) {
				s++
			}
		}
		return true
	})
	fmt.Println(s)
}

func checkSquare(s aoc.XY, g aoc.Grid[rune], w int) bool {
	return g[s] == '#' && g[aoc.XY{
		X: s.X + w,
		Y: s.Y,
	}] == '#' && g[aoc.XY{
		X: s.X,
		Y: s.Y + w,
	}] == '#' && g[aoc.XY{
		X: s.X + w,
		Y: s.Y + w,
	}] == '#'
}
