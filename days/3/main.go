package main

import (
	"fmt"

	"github.com/robryanx/adventofcode2026/util"
)

func main() {
	fmt.Println(part1())
	fmt.Println(part2())
}

func part1() int {
	strSeq, err := util.ReadStrings("3", false, '\n')
	if err != nil {
		panic(err)
	}

	squares := 0
	grid, height, width := util.CompactGrid(strSeq)
	for start := range grid {
		size := min(height-1-start.Y, width-1-start.X)
		for i := 1; i <= size; i++ {
			if _, ok := grid[util.Pos{Y: start.Y + i, X: start.X}]; !ok {
				continue
			}
			if _, ok := grid[util.Pos{Y: start.Y, X: start.X + i}]; !ok {
				continue
			}
			if _, ok := grid[util.Pos{Y: start.Y + i, X: start.X + i}]; !ok {
				continue
			}
			squares++
		}
	}

	return squares
}

func part2() int {
	strSeq, err := util.ReadStrings("3", false, '\n')
	if err != nil {
		panic(err)
	}

	squares := 0
	grid, height, width := util.CompactGrid(strSeq)
	for start := range grid {
		if width-1-start.X == 0 {
			continue
		}
		sizeXMin := 1
		sizeXMax := width - 1 - start.X
		sizeYMin := 0
		sizeYMax := height - 1 - start.Y

		for y := sizeYMin; y <= sizeYMax; y++ {
			for x := sizeXMin; x <= sizeXMax; x++ {
				currY := start.Y + y
				currX := start.X + x

				if _, ok := grid[util.Pos{Y: currY, X: currX}]; !ok {
					continue
				}

				currY += x
				currX -= y

				if _, ok := grid[util.Pos{Y: currY, X: currX}]; !ok {
					continue
				}

				currY -= y
				currX -= x

				if _, ok := grid[util.Pos{Y: currY, X: currX}]; !ok {
					continue
				}

				squares++
			}
		}
	}

	return squares
}
