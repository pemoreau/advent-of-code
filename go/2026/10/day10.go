package main

import (
	_ "embed"
	"fmt"
	"strings"
	"time"

	"github.com/pemoreau/advent-of-code/go/utils"
	"github.com/pemoreau/advent-of-code/go/utils/game2d"
	"github.com/pemoreau/advent-of-code/go/utils/set"
)

//go:embed sample.txt
var inputTest string

func neighbors(p game2d.Pos, grid *game2d.GridChar) []game2d.Pos {
	var result []game2d.Pos
	var neighbors4 = []game2d.Pos{p.N(), p.S(), p.W(), p.E()}

	for i := range len(neighbors4) {
		if v, ok := grid.GetPos(neighbors4[i]); ok && (v != '#') {
			result = append(result, neighbors4[i])
		}
	}
	// fmt.Printf("neighbors %v -> %v\n")
	return result
}

func Part1(input string) int {
	input = strings.TrimSuffix(input, "\n")
	var parts = strings.Split(input, "\n\n")
	var res = 1
	var grids []*game2d.GridChar
	for _, part := range parts {
		var grid = game2d.BuildGridCharFromString(part)
		grids = append(grids, grid)
		var xmin, xmax, ymin, ymax = grid.GetBounds()
		game2d.DisplayMap(grid, '.')
		fmt.Println(xmin, xmax, ymin, ymax)
		var start, goal []game2d.Pos
		for x := xmin; x <= xmax; x++ {
			var y = ymin + 1
			if v, _ := grid.Get(x, y); v == '@' {
				fmt.Printf("v=%c pos=%d,%d\n", v, x, y)
				start = append(start, game2d.Pos{x, y})
			}
			y = ymax - 1
			if v, _ := grid.Get(x, y); v == 'S' {
				fmt.Printf("v=%c pos=%d,%d\n", v, x, y)
				goal = append(goal, game2d.Pos{x, y})
			}
		}
		var sum int
		for i := 0; i < len(start); i++ {
			fmt.Printf("start=%v goal=%v\n", start[i], goal[i])
			from := start[i]
			to := goal[i]
			neighborsF := func(s game2d.Pos) []game2d.Pos { return neighbors(s, grid) }
			costF := func(from, to game2d.Pos) int { return 1 }
			goalF := func(s game2d.Pos) bool { return s == to }
			// _, cost := utils.Astar[game2d.Pos](from, goalF, neighborsF, costF, heuristicF)
			_, cost := utils.Dijkstra[game2d.Pos](from, goalF, neighborsF, costF)
			fmt.Printf("cost = %d\n", cost)
			sum += cost
		}
		fmt.Printf("sum = %d\n", sum)
		res *= sum
	}

	return res
}

type State struct {
	len       int
	positions [12]game2d.Pos
}

func distToGoal(start, goal State, grid *game2d.GridChar) map[game2d.Pos]int {
	var res = make(map[game2d.Pos]int)
	var visited = set.NewSet[game2d.Pos]()
	for i := range goal.len {
		var todo = []game2d.Pos{goal.positions[i]}
		res[goal.positions[i]] = 0
		visited.Add(goal.positions[i])
		for len(todo) > 0 {
			var head = todo[0]
			todo = todo[1:]
			for _, e := range neighbors(head, grid) {
				if visited.Contains(e) {
					continue
				}
				if v, ok := grid.GetPos(e); ok && v == '#' {
					continue
				}
				todo = append(todo, e)
				res[e] = 1 + res[head]
				visited.Add(e)
				fmt.Printf("add %v to todo (%d) dist=%d\n", e, len(todo), 1+res[head])
			}
		}
	}
	return res
}

func neighborsState(state State, grid *game2d.GridChar) []State {
	var posN = state
	for i, r := range state.positions {
		if v, ok := grid.GetPos(r.N()); ok && i < state.len {
			if v != '#' {
				r = r.N()
			}
		}
		posN.positions[i] = r
	}
	var posS = state
	for i, r := range state.positions {
		if v, ok := grid.GetPos(r.S()); ok && i < state.len {
			if v != '#' {
				r = r.S()
			}
		}
		posS.positions[i] = r
	}
	var posE = state
	for i, r := range state.positions {
		if v, ok := grid.GetPos(r.E()); ok && i < state.len {
			if v != '#' {
				r = r.E()
			}
		}
		posE.positions[i] = r
	}
	var posW = state
	for i, r := range state.positions {
		if v, ok := grid.GetPos(r.W()); ok && i < state.len {
			if v != '#' {
				r = r.W()
			}
		}
		posW.positions[i] = r
	}
	var result []State
	for _, s := range []State{posN, posS, posE, posW} {
		if s != state {
			result = append(result, s)
		}
	}
	// fmt.Printf("neighbors %v -> %v\n", state, result)
	return result
}

func Part2(input string) int {
	input = strings.TrimSuffix(input, "\n")
	var parts = strings.Split(input, "\n\n")
	var res = 1
	var grids []*game2d.GridChar
	for _, part := range parts {
		var grid = game2d.BuildGridCharFromString(part)
		grids = append(grids, grid)
		var xmin, xmax, ymin, ymax = grid.GetBounds()
		game2d.DisplayMap(grid, '.')
		fmt.Println(xmin, xmax, ymin, ymax)
		var start, goal State
		var i int
		for x := xmin; x <= xmax; x++ {
			var y = ymin + 1
			if v, _ := grid.Get(x, y); v == '@' {
				fmt.Printf("v=%c pos=%d,%d\n", v, x, y)
				start.positions[i] = game2d.Pos{x, y}
			}
			y = ymax - 1
			if v, _ := grid.Get(x, y); v == 'S' {
				fmt.Printf("v=%c pos=%d,%d\n", v, x, y)
				goal.positions[i] = game2d.Pos{x, y}
				i++
			}
		}
		start.len = i
		goal.len = i

		var distMap = distToGoal(start, goal, grid)
		fmt.Printf("start=%v goal=%v\n", start, goal)
		from := start
		to := goal
		neighborsF := func(s State) []State { return neighborsState(s, grid) }
		costF := func(from, to State) int { return 1 }
		goalF := func(s State) bool { return s == to }
		heuristicF := func(s State) int {
			var res = 0
			for i := range from.len {
				res = max(res, distMap[s.positions[i]])
			}
			return res
		}
		_, cost := utils.Astar[State](from, goalF, neighborsF, costF, heuristicF)
		// _, cost := utils.Dijkstra[State](from, goalF, neighborsF, costF)
		fmt.Printf("cost = %d\n", cost)
		res *= cost

	}
	return res
}

func main() {
	fmt.Println("--2026 day 10 solution--")
	var inputDay = utils.Input()
	start := time.Now()
	fmt.Println("part1: ", Part1(inputDay))
	fmt.Println(time.Since(start))

	start = time.Now()
	fmt.Println("part2: ", Part2(inputDay))
	fmt.Println(time.Since(start))
}
