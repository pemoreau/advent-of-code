package main

import (
	_ "embed"
	"fmt"
	"strings"
	"time"

	"github.com/pemoreau/advent-of-code/go/utils"
	"github.com/pemoreau/advent-of-code/go/utils/game2d"
)

//go:embed sample.txt
var inputTest string

func blockerN(c uint8) bool {
	return strings.ContainsRune("#LJ-", rune(c))
}
func blockerS(c uint8) bool {
	return strings.ContainsRune("#F7-", rune(c))
}
func blockerE(c uint8) bool {
	return strings.ContainsRune("#LF|", rune(c))
}
func blockerW(c uint8) bool {
	return strings.ContainsRune("#J7|", rune(c))
}
func wireN(c uint8) bool {
	return strings.ContainsRune("|F7", rune(c))
}
func wireS(c uint8) bool {
	return strings.ContainsRune("|LJ", rune(c))
}
func wireE(c uint8) bool {
	return strings.ContainsRune("-7J", rune(c))
}
func wireW(c uint8) bool {
	return strings.ContainsRune("-FL", rune(c))
}

func wire(grid *game2d.GridChar, p game2d.Pos) uint8 {
	var c, _ = grid.GetPos(p)
	if c != '.' {
		return c
	}
	var n, s, e, w uint8
	n, _ = grid.GetPos(p.N())
	s, _ = grid.GetPos(p.S())
	e, _ = grid.GetPos(p.E())
	w, _ = grid.GetPos(p.W())
	switch {
	case (blockerN(n) && blockerW(w)) || (wireE(e) && wireS(s)):
		return 'F'
	case (blockerN(n) && blockerE(e)) || (wireW(w) && wireS(s)):
		return '7'
	case (blockerS(s) && blockerW(w)) || (wireN(n) && wireE(e)):
		return 'L'
	case (blockerS(s) && blockerE(e)) || (wireN(n) && wireW(w)):
		return 'J'
	case (blockerN(n) && blockerS(s)) || (wireW(w) && wireE(e)):
		return '-'
	case (blockerW(w) && blockerE(e)) || (wireN(n) && wireS(s)):
		return '|'
	}
	// fmt.Printf(" %c \n%c%c%c\n %c \n", n, w, c, e, s)
	return c
}

func compatible(grid *game2d.GridChar, p game2d.Pos, c uint8) bool {
	var n, s, e, w uint8
	n, _ = grid.GetPos(p.N())
	s, _ = grid.GetPos(p.S())
	e, _ = grid.GetPos(p.E())
	w, _ = grid.GetPos(p.W())
	switch c {
	case '|':
		return !blockerS(s) && !blockerN(n) && !wireE(e) && !wireW(w)
	case '-':
		return !blockerW(w) && !blockerE(e) && !wireN(n) && !wireS(s)
	case 'F':
		return !blockerS(s) && !blockerE(e) && !wireN(n) && !wireW(w)
	case '7':
		return !blockerW(w) && !blockerS(s) && !wireN(n) && !wireE(e)
	case 'L':
		return !blockerN(n) && !blockerE(e) && !wireS(s) && !wireW(w)
	case 'J':
		return !blockerW(w) && !blockerN(n) && !wireE(e) && !wireS(s)
	}
	return false
}

func step(grid *game2d.GridChar) (*game2d.GridChar, bool) {
	var res = false
	var newGrid = game2d.NewGridChar()
	for p, v := range grid.All() {
		var w = wire(grid, p)
		newGrid.SetPos(p, w)
		if w != v {
			// fmt.Printf("%c -> %c\n", v, w)
			res = true
		}
	}
	return newGrid, res
}

func value(c uint8) int {
	switch c {
	case '|':
		return 2
	case '-':
		return 3
	case 'F':
		return 5
	case '7':
		return 7
	case 'L':
		return 11
	case 'J':
		return 13
	}
	return 0
}

func count(grid *game2d.GridChar) int {
	var res int

	for p, v := range grid.All() {
		res += (1 + (p.X)*1000 + (p.Y)) * value(v)
	}
	return res
}

func complete(grid *game2d.GridChar) *game2d.GridChar {
	var changed = true
	for changed {
		grid, changed = step(grid)
	}
	return grid
}

func Part1(input string) int {
	var grid = game2d.BuildGridCharFromString(input)
	// game2d.DisplayMap(grid, '.')
	var xmin, xmax, ymin, ymax = grid.GetBounds()
	for x := xmin - 1; x <= xmax+1; x++ {
		grid.Set(x, ymin-1, '#')
		grid.Set(x, ymax+1, '#')
	}
	for y := ymin - 1; y <= ymax+1; y++ {
		grid.Set(xmin-1, y, '#')
		grid.Set(xmax+1, y, '#')
	}

	return count(complete(grid))
}

const (
	N = 1
	S = 2
	E = 3
	W = 4
)

// entering dir -> exiting dir
func next(grid *game2d.GridChar, p game2d.Pos, dir int) (game2d.Pos, int, bool) {
	v, _ := grid.GetPos(p)
	switch {
	case v == '-' && E == dir:
		return p.E(), E, true
	case v == '-' && W == dir:
		return p.W(), W, true
	case v == '|' && N == dir:
		return p.N(), N, true
	case v == '|' && S == dir:
		return p.S(), S, true
	case v == 'F' && W == dir:
		return p.S(), S, true
	case v == 'F' && N == dir:
		return p.E(), E, true
	case v == '7' && E == dir:
		return p.S(), S, true
	case v == '7' && N == dir:
		return p.W(), W, true
	case v == 'J' && E == dir:
		return p.N(), N, true
	case v == 'J' && S == dir:
		return p.W(), W, true
	case v == 'L' && W == dir:
		return p.N(), N, true
	case v == 'L' && S == dir:
		return p.E(), E, true
	}
	return p, N, false
}

// go as far as possible
func follow(grid *game2d.GridChar, p game2d.Pos, dir int) (game2d.Pos, int, bool) {
	v, _ := grid.GetPos(p)
	if v == '.' {
		return p, dir, true
	}
	if v == '#' {
		return p, dir, false
	}
	p, dir, _ = next(grid, p, dir)
	if p.X == 0 && p.Y == 0 {
		// loop
		return p, dir, true
	}
	return follow(grid, p, dir)
}

type State struct {
	dir int
	pos game2d.Pos
}

func search(grid *game2d.GridChar, trace []State, cpt int) (*game2d.GridChar, bool) {
	//fmt.Printf("search trace=%v len=%d cpt=%d\n", trace, len(trace), cpt)
	if len(trace) == cpt {
		return grid, true
	}

	// search for empy connectable slot
	var last = trace[len(trace)-1]
	var nextPos, nextDir, ok = follow(grid, last.pos, last.dir)

	if nextPos.X == 0 && nextPos.Y == 0 {
		if len(trace) == cpt {
			return grid, true
		}
		return grid, false
	}

	if !ok {
		return grid, false
	}
	cgrid := complete(grid)
	var choice = "F7LJ|-"
	if v, ok := cgrid.GetPos(nextPos); ok && v != '.' {
		choice = string(v)
	}
	for _, c := range choice {
		//fmt.Printf("try %c at %v\n", c, nextPos)
		if !compatible(grid, nextPos, uint8(c)) {
			continue
		}
		grid.SetPos(nextPos, uint8(c))
		trace = append(trace, State{nextDir, nextPos})
		//game2d.DisplayMap(grid, '.')
		var newGrid = grid
		if g, ok := search(newGrid, trace, cpt); ok {
			return g, ok
		} else {
			trace = trace[:len(trace)-1]
			grid.SetPos(nextPos, '.')
		}
	}
	return grid, false
}

func Part2(input string) int {
	var grid = game2d.BuildGridCharFromString(input)
	var xmin, xmax, ymin, ymax = grid.GetBounds()
	for x := xmin - 1; x <= xmax+1; x++ {
		grid.Set(x, ymin-1, '#')
		grid.Set(x, ymax+1, '#')
	}
	for y := ymin - 1; y <= ymax+1; y++ {
		grid.Set(xmin-1, y, '#')
		grid.Set(xmax+1, y, '#')
	}
	//game2d.DisplayMap(grid, '.')

	grid = complete(grid)

	var cpt = 1
	for _, v := range grid.All() {
		if v == '.' {
			cpt++
		}
	}

	var start = State{N, game2d.Pos{0, 0}} // F in corner
	g, _ := search(grid, []State{start}, cpt)
	return count(g)

}

func main() {
	fmt.Println("--2026 day 9 solution--")
	var inputDay = utils.Input()
	start := time.Now()
	fmt.Println("part1: ", Part1(inputDay))
	fmt.Println(time.Since(start))

	start = time.Now()
	fmt.Println("part2: ", Part2(inputDay))
	fmt.Println(time.Since(start))
}
