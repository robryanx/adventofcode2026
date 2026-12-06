package main

import (
	"container/heap"
	"fmt"
	"slices"
	"strings"

	"github.com/robryanx/adventofcode2026/util"
)

func main() {
	fmt.Println(part1())
	fmt.Println(part2())
}

func part1() string {
	strSeq, err := util.ReadStrings("6", false, '\n')
	if err != nil {
		panic(err)
	}

	connections := make(map[string][]string)
	best := make(map[string]int)
	for row := range strSeq {
		sides := strings.Split(row, "-")
		best[sides[0]] = 10000

		for c := range strings.SplitSeq(sides[1], ",") {
			connections[sides[0]] = append(connections[sides[0]], c)
			connections[c] = append(connections[c], sides[0])
			best[c] = 10000
		}
	}

	for id, connectedTo := range connections {
		if len(connectedTo) == 3 {
			var h minPriorityQueue
			heap.Init(&h)
			heap.Push(&h, pqItem{id, 0})

			for h.Len() > 0 {
				cost := heap.Pop(&h).(pqItem)
				for _, connectionId := range connections[cost.id] {
					if len(connections[connectionId]) != 4 {
						continue
					}
					nextCost := cost.cost + 1
					if nextCost < best[connectionId] {
						best[connectionId] = nextCost
						heap.Push(&h, pqItem{connectionId, nextCost})
					}
				}
			}
		}
	}

	var bestId string
	var bestCost int
	for id, cost := range best {
		if cost == 10000 {
			continue
		}

		if cost > bestCost {
			bestCost = cost
			bestId = id
		}
	}

	return bestId
}

type pos struct {
	y int
	x int
}

func part2() string {
	strSeq, err := util.ReadStrings("6", false, '\n')
	if err != nil {
		panic(err)
	}

	connections := make(map[string][]string)
	for row := range strSeq {
		sides := strings.Split(row, "-")

		for c := range strings.SplitSeq(sides[1], ",") {
			connections[sides[0]] = append(connections[sides[0]], c)
			connections[c] = append(connections[c], sides[0])
		}
	}

	var corners []string
	for node, sides := range connections {
		if len(sides) == 2 {
			corners = append(corners, node)
		}
	}

	sideA := buildSide(connections, corners, corners[0], "")
	sideB := buildSide(connections, corners, corners[0], sideA[1])

	lookup := map[string]pos{}
	for x, val := range sideA {
		lookup[val] = pos{0, x}
	}

	var grid [][]string
	grid = append(grid, sideA)
	for y := 1; y < len(sideB); y++ {
		row := make([]string, len(sideA))
		row[0] = sideB[y]
		lookup[sideB[y]] = pos{y, 0}
		grid = append(grid, row)
	}

	for y := 1; y < len(grid); y++ {
		for x := 1; x < len(grid[0]); x++ {
			val := intersect(connections[grid[y-1][x]], connections[grid[y][x-1]], lookup)
			grid[y][x] = val
			lookup[val] = pos{y, x}
		}
	}

	keys := []string{"1", "2", "3"}

	moveToY := []int{47, 29, 56}
	moveToX := []int{30, 59, 35}

	var xMove *int
	var xInverted bool
	var flipped bool
	yMove, yInverted := resolvePos(pickY(keys, lookup), moveToY, len(grid)-1)
	if yMove == nil {
		yMove, yInverted = resolvePos(pickX(keys, lookup), moveToY, len(grid)-1)
		xMove, xInverted = resolvePos(pickY(keys, lookup), moveToX, len(grid[0])-1)
		flipped = true
	} else {
		xMove, xInverted = resolvePos(pickX(keys, lookup), moveToX, len(grid[0])-1)
	}

	targetY := lookup["2026"].y
	targetX := lookup["2026"].x

	if flipped {
		targetY, targetX = targetX, targetY
	}
	if yInverted {
		targetY = (len(grid) - 1) - targetY
	}
	if xInverted {
		targetX = (len(grid[0]) - 1) - targetX
	}

	return fmt.Sprintf("%d,%d", targetY+*yMove, targetX+*xMove)
}

func pickY(keys []string, lookup map[string]pos) []int {
	var list []int
	for _, key := range keys {
		list = append(list, lookup[key].y)
	}
	return list
}

func pickX(keys []string, lookup map[string]pos) []int {
	var list []int
	for _, key := range keys {
		list = append(list, lookup[key].x)
	}
	return list
}

func resolvePos(pList []int, moveTo []int, max int) (*int, bool) {
	var curr *int
	for i, p := range pList {
		posY := moveTo[i] - (max - p)
		if curr == nil {
			curr = &posY
		} else if posY != *curr {
			curr = nil
			break
		}
	}
	if curr != nil {
		return curr, true
	}

	for i, p := range pList {
		posY := moveTo[i] - p
		if curr == nil {
			curr = &posY
		} else if posY != *curr {
			curr = nil
			break
		}
	}

	return curr, false
}

func intersect(a, b []string, lookup map[string]pos) string {
	for _, aVal := range a {
		for _, bVal := range b {
			if aVal == bVal {
				if _, ok := lookup[aVal]; !ok {
					return aVal
				}
			}
		}
	}

	return ""
}

func buildSide(connections map[string][]string, corners []string, start, skip string) []string {
	curr := start
	side := []string{curr}
	for {
		for _, connection := range connections[curr] {
			if connection != skip && len(connections[connection]) < 4 && !slices.Contains(side, connection) {
				side = append(side, connection)
				curr = connection
				break
			}
		}

		if slices.Contains(corners, curr) {
			break
		}
	}

	return side
}

type pqItem struct {
	id   string
	cost int
}

type minPriorityQueue []pqItem

func (pq minPriorityQueue) Len() int { return len(pq) }

func (pq minPriorityQueue) Less(i, j int) bool {
	return pq[i].cost < pq[j].cost
}

func (pq minPriorityQueue) Swap(i, j int) { pq[i], pq[j] = pq[j], pq[i] }

func (pq *minPriorityQueue) Push(x any) {
	*pq = append(*pq, x.(pqItem))
}

func (pq *minPriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}
