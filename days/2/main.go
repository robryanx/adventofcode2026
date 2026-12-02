package main

import (
	"fmt"

	"github.com/robryanx/adventofcode2026/util"
)

func main() {
	fmt.Println(part1())
	fmt.Println(part2())
}

var sequence = []byte{'r', 'o', 'y', 'g', 'b', 'v'}
var pairs = map[[2]byte]int8{}

func init() {
	for i := range len(sequence) {
		for j := i + 1; j <= i+len(sequence); j++ {
			pairs[[2]byte{sequence[i], sequence[j%len(sequence)]}] = int8(j - i)
		}
	}
}

func part1() int {
	byteSeq, err := util.ReadBytes("2", false)
	if err != nil {
		panic(err)
	}

	total := 0
	curr := byte('r')
	for ch := range byteSeq {
		total += int(pairs[[2]byte{curr, ch}])
		curr = ch
	}

	return total
}

func part2() int {
	byteSeq, err := util.ReadBytes("2", false)
	if err != nil {
		panic(err)
	}

	total := 0
	counts := map[byte]int{}
	for ch := range byteSeq {
		counts[ch]++
	}

	// gap is how many places from optimal the gap between priority we jump
	gap := 0
	var priority = []byte{'r', 'v', 'b', 'g', 'y', 'o'}
	for _, ch := range priority {
		if counts[ch] == 0 {
			gap++
			continue
		}

		total += (counts[ch] - 1) * 6
		total += 5 - gap

		gap = 0
	}

	// add one back for the initial jump in being 6 instead of 5
	return total + 1
}
