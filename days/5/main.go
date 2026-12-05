package main

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/robryanx/adventofcode2026/util"
)

func main() {
	fmt.Println(part1())
	fmt.Println(part2())
}

type Rule interface {
	update(int) int
}

type Remove struct{}

func (r Remove) update(current int) int {
	return current / 10
}

type Octal struct{}

func (r Octal) update(current int) int {
	octal := 0
	place := 1

	for current > 0 {
		octal += (current % 8) * place
		current /= 8
		place *= 10
	}

	return octal
}

type Add struct {
	num int
}

func (r Add) update(current int) int {
	return current*10 + r.num
}

type Times struct {
	num int
}

func (r Times) update(current int) int {
	return current * r.num
}

type Divide struct {
	num int
}

func (r Divide) update(current int) int {
	return current / r.num
}

type Replace struct {
	find    int
	replace int
}

func (r Replace) update(current int) int {
	if current == 0 && r.find == 0 {
		return r.replace
	}

	result := 0
	multiplier := 1

	for current > 0 {
		digit := current % 10
		if digit == r.find {
			digit = r.replace
		}
		result += digit * multiplier
		multiplier *= 10
		current /= 10
	}

	return result
}

var addRegex = regexp.MustCompile(`\[([0-9]{1})\]`)
var timesRegex = regexp.MustCompile(`\[\*([0-9]{1})\]`)
var divideRegex = regexp.MustCompile(`\[\/([0-9]{1})\]`)
var replaceRegex = regexp.MustCompile(`\[([0-9]{1})->([0-9]{1})\]`)

func part1() int {
	return runWithDepthLimit(3)
}

func part2() int {
	return runWithDepthLimit(-1)
}

func runWithDepthLimit(limit int) int {
	strSeq, err := util.ReadStrings("5", false, ' ')
	if err != nil {
		panic(err)
	}

	var rules []Rule
	for rule := range strSeq {
		if rule == "[bksp]" {
			rules = append(rules, Remove{})
		} else if rule == "[oct]" {
			rules = append(rules, Octal{})
		} else if match := addRegex.FindStringSubmatch(rule); match != nil {
			rules = append(rules, Add{
				num: mustInt(match[1]),
			})
		} else if match := timesRegex.FindStringSubmatch(rule); match != nil {
			rules = append(rules, Times{
				num: mustInt(match[1]),
			})
		} else if match := divideRegex.FindStringSubmatch(rule); match != nil {
			rules = append(rules, Divide{
				num: mustInt(match[1]),
			})
		} else if match := replaceRegex.FindStringSubmatch(rule); match != nil {
			rules = append(rules, Replace{
				find:    mustInt(match[1]),
				replace: mustInt(match[2]),
			})
		}
	}

	totals := process(rules, limit)

	total := 0
	for count := range totals {
		total += count
	}

	return total
}

func mustInt(s string) int {
	num, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return num
}

type node struct {
	current int
	depth   int
}

func process(rules []Rule, depthLimit int) map[int]struct{} {
	queue := []node{{current: 0, depth: 0}}
	totals := make(map[int]struct{}, 1000)

	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]

		if _, ok := totals[n.current]; ok {
			continue
		}
		totals[n.current] = struct{}{}
		if n.depth == depthLimit {
			continue
		}

		for _, rule := range rules {
			next := rule.update(n.current)
			if next > 9999 {
				continue
			}

			queue = append(queue, node{current: next, depth: n.depth + 1})
		}
	}

	return totals
}
