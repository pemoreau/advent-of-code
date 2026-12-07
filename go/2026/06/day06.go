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

// dist from current
func computeDist(current string, graph map[string]set.Set[string]) map[string]int {
	var todo = []string{current}
	var res = make(map[string]int)
	var visited = set.NewSet[string]()
	res[current] = 0
	// fmt.Printf("computeDist current=%s\n", current)
	for len(todo) > 0 {
		var head = todo[0]
		todo = todo[1:]
		visited.Add(head)
		for e := range graph[head] {
			if !visited.Contains(e) {
				visited.Add(e)
				todo = append(todo, e)
				res[e] = res[head] + 1
				// fmt.Printf("dist %s=%d dist %s=%d\n", head, res[head], e, res[e])
			}
		}
	}
	return res
}

func Part2(input string) string {
	var graph = readGraph(input)
	var corners []string
	for k, v := range graph {
		if len(v) == 2 {
			corners = append(corners, k)
		}
	}
	var lenCote = int(math.Sqrt(float64(len(graph))))
	for i := range 4 {
		var corner = corners[i]
		var distCorner = computeDist(corner, graph)
		for j := range 4 {
			var otherCorner string
			if distCorner[corners[j]] == lenCote-1 {
				otherCorner = corners[j]
			} else {
				continue
			}
			var distOtherCorner = computeDist(otherCorner, graph)
			// fmt.Printf("start=%s dist=%v\n", corner, distCorner)
			// fmt.Printf("start=%s dist=%v\n", otherCorner, distOtherCorner)
			// compute position of each element
			var positions = make(map[string]game2d.Pos)
			for e := range graph {
				var d1 = distCorner[e]
				var d2 = distOtherCorner[e]
				// d1+d2 = lenCote-1 + 2*Y
				// d1 = X+Y
				var Y = (d1 + d2 - (lenCote - 1)) / 2
				var X = d1 - Y
				positions[e] = game2d.Pos{X, Y}
				// fmt.Printf("e=%s d1=%d d2=%d L=%d => X=%d Y=%d\n", e, d1, d2, lenCote, positions[e].X, positions[e].Y)
			}
			var pos1 = game2d.Pos{47, 30}
			var pos2 = game2d.Pos{29, 59}
			var pos3 = game2d.Pos{56, 35}
			// var pos1 = game2d.Pos{11, 20}
			// var pos2 = game2d.Pos{10, 22}
			// var pos3 = game2d.Pos{12, 20}

			var dp12 = pos1.Sub(pos2)
			var dp13 = pos1.Sub(pos3)
			var dp23 = pos2.Sub(pos3)
			// fmt.Printf("*** 1-2=%v 1-3=%v 2-3=%v\n", dp12, dp13, dp23)
			// var search = "7"
			var search = "2026"

			var d12 = positions["1"].Sub(positions["2"])
			var d13 = positions["1"].Sub(positions["3"])
			var d23 = positions["2"].Sub(positions["3"])
			// fmt.Printf("*** 1-2=%v 1-3=%v 2-3=%v\n", d12, d13, d23)
			if d12 == dp12 && d13 == dp13 && d23 == dp23 {
				var pos = positions[search].Sub(positions["1"]).Add(pos1)
				return fmt.Sprintf("%d,%d", pos.X, pos.Y)
			}
		}
	}
	return "not found"
}

func main() {
	fmt.Println("--2026 day 04 solution--")
	var inputDay = utils.Input()
	start := time.Now()
	fmt.Println("part1: ", Part1(inputDay))
	fmt.Println(time.Since(start))

	start = time.Now()
	fmt.Println("part2: ", Part2(inputDay))
	fmt.Println(time.Since(start))
}
