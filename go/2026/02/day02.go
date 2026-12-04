package main

import (
	_ "embed"
	"fmt"
	"strings"
	"time"

	"github.com/pemoreau/advent-of-code/go/utils"
)

//go:embed sample.txt
var inputTest string

func Part1(input string) int {
	input = strings.TrimSuffix(input, "\n")
	var pattern = "roygbv"
	var dist = make(map[uint8]map[uint8]int)
	for i, start := range pattern {
		dist[uint8(start)] = make(map[uint8]int)
		for j, dest := range pattern {
			var d = (j + len(pattern) - i)
			if d > len(pattern) {
				d = d - len(pattern)
			}
			dist[uint8(start)][uint8(dest)] = d
			// fmt.Printf("%c -> %c : %d\n", start, dest, d)
		}

	}
	// fmt.Println(dist)
	var res int
	var pos = 'r'
	for _, c := range input {
		d := dist[uint8(pos)][uint8(c)]
		fmt.Printf("%c -> %c : %d\n", pos, c, d)
		res += d
		pos = c
	}
	return res
}

func Part2(input string) int {
	input = strings.TrimSuffix(input, "\n")
	var pattern = "roygbv"
	var dist = make(map[uint8]map[uint8]int)
	for i, start := range pattern {
		dist[uint8(start)] = make(map[uint8]int)
		for j, dest := range pattern {
			var d = (j + len(pattern) - i)
			if d > len(pattern) {
				d = d - len(pattern)
			}
			dist[uint8(start)][uint8(dest)] = d
		}
	}
	var res int
	var occur = make(map[uint8]int)
	for _, c := range input {
		occur[uint8(c)] += 1
	}
	var pos = uint8('r')
	for {
		var maxdist int
		var candidate uint8
		for c, v := range occur {
			if v > 0 {
				d := dist[pos][uint8(c)]
				if d > maxdist {
					maxdist = d
					candidate = c
				}
			}
		}
		fmt.Printf("%c -> %c : %d\n", pos, candidate, maxdist)
		if candidate > 0 {
			occur[candidate] -= 1
			pos = candidate
			res += maxdist
		} else {
			break
		}

	}
	return res
}

func main() {
	fmt.Println("--2026 day 02 solution--")
	var inputDay = utils.Input()
	start := time.Now()
	fmt.Println("part1: ", Part1(inputDay))
	fmt.Println(time.Since(start))

	start = time.Now()
	fmt.Println("part2: ", Part2(inputDay))
	fmt.Println(time.Since(start))
}
