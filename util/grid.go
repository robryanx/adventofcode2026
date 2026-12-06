package util

import (
	"fmt"
	"iter"
)

type Pos struct {
	Y int
	X int
}

func CompactGrid(rows iter.Seq[string]) (map[Pos]struct{}, int, int) {
	grid := make(map[Pos]struct{})
	y := 0
	xLen := 0
	for row := range rows {
		xLen = len(row)
		for x, ch := range row {
			if ch == '#' {
				grid[Pos{y, x}] = struct{}{}
			}
		}

		y++
	}

	return grid, y, xLen
}

func PrintGrid(grid [][]byte) {
	for y := 0; y < len(grid); y++ {
		fmt.Printf("%s\n", string(grid[y]))
	}
}
