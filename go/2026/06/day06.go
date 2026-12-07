package main

import (
	_ "embed"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/pemoreau/advent-of-code/go/utils"
	"github.com/pemoreau/advent-of-code/go/utils/game2d"
	"github.com/pemoreau/advent-of-code/go/utils/set"
)

//go:embed sample.txt
var inputTest string

// return the 2 unexplored successors
func nextUnexplored(current string, graph map[string]set.Set[string], explored set.Set[string]) []string {
	var next []string
	for s := range graph[current] {
		if !explored.Contains(s) {
			next = append(next, s)
		}
	}
	// fmt.Printf("next2: current=%v explored=%v next=%v\n", current, explored, next)
	return next
}

func nextMainDiag(current string, graph map[string]set.Set[string], explored set.Set[string]) string {
	var nexts = nextUnexplored(current, graph, explored)
	explored.AddAll(nexts...)
	// fmt.Printf("nextDiag: next2=%v explored=%v\n", nexts, explored)
	if len(nexts) < 2 {
		return ""
	}
	var next21 = nextUnexplored(nexts[0], graph, explored)
	var next22 = nextUnexplored(nexts[1], graph, explored)
	explored.AddAll(next21...)
	explored.AddAll(next22...)
	if len(next21) > 0 && len(next22) > 0 && next21[0] == next22[0] {
		return next21[0]
	}
	if len(next21) > 0 && len(next22) > 1 && next21[0] == next22[1] {
		return next21[0]
	}
	if len(next21) > 1 && len(next22) > 0 && next21[1] == next22[0] {
		return next21[1]
	}
	if len(next21) > 1 && len(next22) > 1 && next21[1] == next22[1] {
		return next21[1]
	}
	fmt.Println("ERROR")
	return ""
}

// assign a postion to each element of main diag
func markMainDiag(current string, positions map[string]game2d.Pos, graph map[string]set.Set[string], explored set.Set[string]) {
	var pos = positions[current]
	for {
		current = nextMainDiag(current, graph, explored)
		if current == "" {
			break
		}
		pos.X += 1
		pos.Y += 1
		positions[current] = pos
	}
}

type Graph map[string]set.Set[string]

func readGraph(input string) Graph {
	input = strings.TrimSuffix(input, "\n")
	var lines = strings.Split(input, "\n")
	var graph = make(map[string]set.Set[string])
	for _, line := range lines {
		var parts = strings.Split(line, "-")
		var origin = parts[0]
		if _, ok := graph[origin]; !ok {
			graph[origin] = set.NewSet[string]()
		}
		for _, sommet := range strings.Split(parts[1], ",") {
			graph[origin].Add(sommet)
			if _, ok := graph[sommet]; !ok {
				graph[sommet] = set.NewSet[string]()
			}
			graph[sommet].Add(origin)
		}
	}
	return graph
}

func Part1(input string) int {
	var graph = readGraph(input)
	var res int
	var corners []string
	for k, v := range graph {
		if len(v) == 2 {
			corners = append(corners, k)
		}
	}
	var lenCote = int(math.Sqrt(float64(len(graph))))
	var current = corners[0]
	var explored = set.NewSet[string]()
	explored.Add(current)
	var dist = (lenCote - 1) / 2
	for dist > 0 {
		// fmt.Printf("current = %s dist=%d\n", current, dist)
		current = nextMainDiag(current, graph, explored)
		dist--
	}
	res, _ = strconv.Atoi(current)
	return res
}

func closeToPosition(current string, graph map[string]set.Set[string], positions map[string]game2d.Pos) bool {
	for e := range graph[current] {
		if _, ok := positions[e]; ok {
			return true
		}
	}
	return false
}

func nextBorderDiag(current string, previous string, graph map[string]set.Set[string], positions map[string]game2d.Pos) string {
	var nextBorder string
	for e := range graph[current] {
		if _, ok := positions[e]; !ok && e != previous {
			nextBorder = e
			break
		}
	}

	for e := range graph[nextBorder] {
		if _, ok := positions[e]; !ok && closeToPosition(e, graph, positions) {
			return e
		}
	}
	return ""
}

// dist from current
func computeDist(current string, graph map[string]set.Set[string]) map[string]int {
	var todo = []string{current}
	var res = make(map[string]int)
	res[current] = 0
	for len(todo) > 0 {
		var head = todo[0]
		todo = todo[1:]
		for e := range graph[head] {
			todo = append(todo, e)
			res[e] = res[head] + 1
		}
	}
	return res
}

func Part2(input string) int {
	var graph = readGraph(input)
	var res int
	var corners []string
	for k, v := range graph {
		if len(v) == 2 {
			corners = append(corners, k)
		}
	}

	// mark main diag
	var positions = make(map[string]game2d.Pos)
	var current = corners[0]
	positions[current] = game2d.Pos{0, 0}
	var explored = set.NewSet[string]()
	explored.Add(current)
	markMainDiag(current, positions, graph, explored)

	var next = graph[current].Values()
	var e1 = next[0]
	var e2 = next[1]
	var todo = []string{e1, e2}
	positions[e1] = positions[current].E()
	positions[e2] = positions[current].S()
	for len(todo) > 0 {
		var head = todo[0]
		var posHead = positions[head]
		fmt.Printf("explore: %s pos=%v\n", head, posHead)
		todo = todo[1:]
		var explored = set.NewSet[string]()
		for k := range positions {
			explored.Add(k)
		}
		markMainDiag(head, positions, graph, explored)
		fmt.Println("explore diag", head, positions[head])
		fmt.Println(positions)
		var first = true
		for v := range graph[head] {
			// fmt.Printf("search add todo: %s\n", v)
			if _, ok := positions[v]; !ok {
				if first {
					first = false
					positions[v] = posHead.S()
				} else {
					positions[v] = posHead.E()
				}
				// fmt.Printf("posHead=%v pos=%v\n", posHead, positions[v])
				todo = append(todo, v)
			}
		}
	}

	fmt.Println(positions)

	return res
}

func main() {
	fmt.Println("--2026 day 04 solution--")
	var inputDay = utils.Input()
	start := time.Now()
	fmt.Println("part1: ", Part1(inputDay))
	fmt.Println(time.Since(start))

	start = time.Now()
	fmt.Println("part2: ", Part2(inputTest))
	// fmt.Println("part2: ", Part2(inputDay))
	fmt.Println(time.Since(start))
}
