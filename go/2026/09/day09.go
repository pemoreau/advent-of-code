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

func hamilton(grid *game2d.GridChar) bool {
	var todo []game2d.Pos
	var cpt int

	for p, v := range grid.All() {
		if v != '#' {
			cpt++
			if len(todo) == 0 {
				todo = append(todo, p)
			}
		}
	}

	var visited = set.NewSet[game2d.Pos]()
	for len(todo) > 0 {
		var head = todo[0]
		todo = todo[1:]
		visited.Add(head)
		v, _ := grid.GetPos(head)
		var next []game2d.Pos = nil
		switch v {
		case '-':
			next = append(next, head.E(), head.W())
		case '|':
			next = append(next, head.N(), head.S())
		case 'F':
			next = append(next, head.S(), head.E())
		case '7':
			next = append(next, head.W(), head.S())
		case 'J':
			next = append(next, head.N(), head.W())
		case 'L':
			next = append(next, head.N(), head.E())
		}
		for _, p := range next {
			if !visited.Contains(p) {
				todo = append(todo, p)
			}
		}
	}
	//fmt.Printf("cpt=%d #visited=%d\n", cpt, len(visited))
	return len(visited) == cpt
}

func search(grid *game2d.GridChar, todo []game2d.Pos) (*game2d.GridChar, bool) {
	//fmt.Printf("search #todo=%v\n", len(todo))
	if len(todo) == 0 {
		return grid, hamilton(grid)
	}

	// search for empy connectable slot
	var head game2d.Pos
	for len(todo) > 0 {
		head = todo[0]
		todo = todo[1:]
		var v, n, s, e, w uint8
		v, _ = grid.GetPos(head)
		n, _ = grid.GetPos(head.N())
		s, _ = grid.GetPos(head.S())
		e, _ = grid.GetPos(head.E())
		w, _ = grid.GetPos(head.W())
		if v == '.' && (wireN(n) || wireS(s) || wireE(e) || wireW(w)) {
			break
		}
	}

	for _, c := range "F7LJ|-" {
		//fmt.Printf("try %c at %v\n", c, head)
		if !compatible(grid, head, uint8(c)) {
			continue
		}
		grid.SetPos(head, uint8(c))
		//game2d.DisplayMap(grid, '.')
		var newGrid = complete(grid)
		//fmt.Println("complete")
		//game2d.DisplayMap(newGrid, '.')

		var newTodo []game2d.Pos
		for _, p := range todo {
			if v, _ := newGrid.GetPos(p); v == '.' {
				newTodo = append(newTodo, p)
			}
		}
		//	fmt.Printf("newTodo=%v\n", newTodo)

		if g, ok := search(newGrid, newTodo); ok {
			return g, ok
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
	var todo []game2d.Pos
	for p, v := range grid.All() {
		if v == '.' {
			todo = append(todo, p)
		}
	}
	g, _ := search(grid, todo)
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
