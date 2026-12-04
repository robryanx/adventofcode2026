package main

import (
	"bytes"
	"fmt"
	"slices"

	"github.com/robryanx/adventofcode2026/util"
)

func main() {
	fmt.Println(part1())
	fmt.Println(part2())
}

func part1() int {
	strSeq, err := util.ReadStrings("4", false, '\n')
	if err != nil {
		panic(err)
	}

	total := 0
	for row := range strSeq {
		rowMin := len(row)
		for i := 1; i < len(row); i++ {
			compare := []byte(row[:i])
			rowCheck := []byte(row)
			found := true
			for j := i; j < len(row); j++ {
				pos := j % len(compare)
				if compare[pos] == '?' {
					compare[pos] = rowCheck[j]
				}
				if rowCheck[j] == '?' {
					rowCheck[j] = compare[pos]
				}

				if compare[pos] != rowCheck[j] {
					found = false
					break
				}
			}

			if found {
				rowMin = i
				break
			}
		}

		total += rowMin
	}

	return total

}

func part2() int {
	bytesSeq, err := util.ReadBytes("4", false)
	if err != nil {
		panic(err)
	}

	row := bytes.ReplaceAll(slices.Collect(bytesSeq), []byte{'\n'}, []byte{})

	for i := 1; i < len(row); i++ {
		curr := slices.Clone(row)
		compare := curr[:i]
		rowCheck := curr
		found := true
		for j := i; j < len(row); j++ {
			pos := j % len(compare)
			if compare[pos] == '?' {
				compare[pos] = rowCheck[j]
			}
			if rowCheck[j] == '?' {
				rowCheck[j] = compare[pos]
			}

			if compare[pos] != rowCheck[j] {
				found = false
				break
			}
		}

		if found {
			return i
		}
	}

	return len(row)
}
