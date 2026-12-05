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

type RuleType int32

const (
	RuleType_Add = iota
	RuleType_Remove
	RuleType_Times
	RuleType_Divide
	RuleType_Replace
	RuleType_Octal
)

type Rule struct {
	ruleType RuleType
	num      int
	find     int
	replace  int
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
			rules = append(rules, Rule{
				ruleType: RuleType_Remove,
			})
		} else if rule == "[oct]" {
			rules = append(rules, Rule{
				ruleType: RuleType_Octal,
			})
		} else if match := addRegex.FindStringSubmatch(rule); match != nil {
			rules = append(rules, Rule{
				ruleType: RuleType_Add,
				num:      mustInt(match[1]),
			})
		} else if match := timesRegex.FindStringSubmatch(rule); match != nil {
			rules = append(rules, Rule{
				ruleType: RuleType_Times,
				num:      mustInt(match[1]),
			})
		} else if match := divideRegex.FindStringSubmatch(rule); match != nil {
			rules = append(rules, Rule{
				ruleType: RuleType_Divide,
				num:      mustInt(match[1]),
			})
		} else if match := replaceRegex.FindStringSubmatch(rule); match != nil {
			rules = append(rules, Rule{
				ruleType: RuleType_Replace,
				find:     mustInt(match[1]),
				replace:  mustInt(match[2]),
			})
		}
	}

	totals := make(map[int]int, 1000)
	rec(0, rules, 0, limit, totals)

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

func rec(current int, rules []Rule, depth, depthLimit int, totals map[int]int) {
	if d, ok := totals[current]; ok && d <= depth {
		return
	}
	totals[current] = depth
	if depth == depthLimit {
		return
	}

	for _, rule := range rules {
		var next int
		switch rule.ruleType {
		case RuleType_Remove:
			next = remove(current)
		case RuleType_Octal:
			next = octal(current)
		case RuleType_Add:
			next = add(current, rule.num)
		case RuleType_Times:
			next = times(current, rule.num)
		case RuleType_Divide:
			next = divide(current, rule.num)
		case RuleType_Replace:
			next = replace(current, rule.find, rule.replace)
		}

		if next > 9999 {
			continue
		}

		rec(next, rules, depth+1, depthLimit, totals)
	}
}

func add(current, num int) int {
	return current*10 + num
}

func remove(current int) int {
	return current / 10
}

func times(current, num int) int {
	return current * num
}

func divide(current, num int) int {
	return current / num
}

func replace(current int, find, replace int) int {
	if current == 0 && find == 0 {
		return replace
	}

	result := 0
	multiplier := 1

	for current > 0 {
		digit := current % 10
		if digit == find {
			digit = replace
		}
		result += digit * multiplier
		multiplier *= 10
		current /= 10
	}

	return result
}

func octal(current int) int {
	octal := 0
	place := 1

	for current > 0 {
		octal += (current % 8) * place
		current /= 8
		place *= 10
	}

	return octal
}
