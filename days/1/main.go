package main

import (
	"cmp"
	"fmt"
	"iter"
	"slices"
	"strconv"

	"github.com/robryanx/adventofcode2026/util"
)

func main() {
	fmt.Println(part1())
	fmt.Println(part2())
}

func part1() int {
	strSeq, err := util.ReadStrings("1", false, '\n')
	if err != nil {
		panic(err)
	}

	return sorted(strSeq, Direction_Desc)
}

func part2() int {
	strSeq, err := util.ReadStrings("1", false, '\n')
	if err != nil {
		panic(err)
	}

	return sorted(strSeq, Direction_Asc)
}

type Direction int

const (
	Direction_Desc = iota
	Direction_Asc
)

func sorted(strSeq iter.Seq[string], dir Direction) int {
	lookup := make(map[string]int8, 1000)
	for row := range strSeq {
		lookup[row]++
	}

	var list []string
	for key := range lookup {
		list = append(list, key)
	}

	slices.SortFunc(list, func(a, b string) int {
		if dir == Direction_Desc {
			return cmp.Compare(lookup[b], lookup[a])
		}

		return cmp.Compare(lookup[a], lookup[b])
	})

	items := mapFunc(list[:3], func(item string) int {
		num, err := strconv.Atoi(item)
		if err != nil {
			panic(err)
		}

		return num
	})

	return items[0] * items[1] * items[2]
}

func mapFunc[T comparable, N any](list []T, m func(T) N) []N {
	out := make([]N, len(list))
	for i, item := range list {
		out[i] = m(item)
	}
	return out
}
