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

func compute(name string, locations map[string]string, positions map[string]game2d.Pos) game2d.Pos {
	if p, ok := positions[name]; ok {
		return p
	}
	var parts = strings.Split(locations[name], " ")
	// is at 10606,13707
	if parts[0] == "is" && parts[1] == "at" {
		var x, y int
		fmt.Sscanf(parts[2], "%d,%d", &x, &y)
		positions[name] = game2d.Pos{x, y}
		return positions[name]
	}
	// is +17,-161 from A
	if parts[0] == "is" && parts[2] == "from" {
		var from = compute(parts[3], locations, positions)
		var x, y int
		fmt.Sscanf(parts[1], "%d,%d", &x, &y)
		positions[name] = game2d.Pos{x, y}.Add(from)
		return positions[name]
	}
	// is between E and B
	if parts[0] == "is" && parts[1] == "between" {
		var a = compute(parts[2], locations, positions)
		var b = compute(parts[4], locations, positions)
		var ab = a.Add(b)
		positions[name] = game2d.Pos{ab.X / 2, ab.Y / 2}
		return positions[name]
	}
	return game2d.Pos{-1, -1}
}

func Part1(input string) string {
	input = strings.TrimSuffix(input, "\n")
	var lines = strings.Split(input, "\n")

	var locations = make(map[string]string)
	var positions = make(map[string]game2d.Pos)
	for _, line := range lines {
		var parts = strings.SplitN(line, " ", 2)
		locations[parts[0]] = parts[1]
	}
	var res = compute("SHOVEL", locations, positions)
	return fmt.Sprintf("%d,%d", res.X, res.Y)
}

func Part2(input string) string {
	input = strings.TrimSuffix(input, "\n")
	var lines = strings.Split(input, "\n")

	var locations = make(map[string]string)
	var positions = make(map[string]game2d.Pos)
	for _, line := range lines {
		var parts = strings.SplitN(line, " ", 2)
		locations[parts[0]] = parts[1]
	}
	//MSMWW is -14,-68 from X
	var res = compute("MSMWW", locations, positions)
	return fmt.Sprintf("%d,%d", res.X+14, res.Y+68)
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
