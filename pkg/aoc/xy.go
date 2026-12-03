package aoc

import (
	"fmt"
	"sort"
)

type XY struct {
	X int
	Y int
}

type Grid[T any] map[XY]T

func Offset(a, b XY) XY {
	return XY{
		X: a.X - b.X,
		Y: a.Y - b.Y,
	}
}

func (g Grid[T]) Walk(fn func(pos XY, value T) bool) {
	positions := make([]XY, 0, len(g))

	for pos := range g {
		positions = append(positions, pos)
	}

	sort.Slice(positions, func(i, j int) bool {
		if positions[i].Y != positions[j].Y {
			return positions[i].Y < positions[j].Y
		}
		return positions[i].X < positions[j].X
	})

	for _, pos := range positions {
		if !fn(pos, g[pos]) {
			return
		}
	}
}

func (g Grid[T]) Print(f func(T) string) {
	if len(g) == 0 {
		fmt.Println("Grid is empty.")
		return
	}

	// Determine bounds of the grid
	var minX, minY, maxX, maxY int

	for coord := range g {
		if coord.X < minX {
			minX = coord.X
		}
		if coord.X > maxX {
			maxX = coord.X
		}
		if coord.Y < minY {
			minY = coord.Y
		}
		if coord.Y > maxY {
			maxY = coord.Y
		}
	}

	// Print the grid
	for y := minY; y <= maxY; y++ { // Start from maxY to print top-down
		for x := minX; x <= maxX; x++ {
			val, ok := g[XY{X: x, Y: y}]
			if ok {
				fmt.Print(f(val))
			} else {
				fmt.Print(" ") // Empty cell
			}
		}
		fmt.Println() // Newline for next row
	}
}
