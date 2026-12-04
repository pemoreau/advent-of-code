package main

import (
	_ "embed"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/pemoreau/advent-of-code/go/utils"
)

//go:embed sample.txt
var inputTest string

func Part1(input string) int {
	input = strings.TrimSuffix(input, "\n")
	var lines = strings.Split(input, "\n")
	var res int
	var occur = map[int]int{}
	for _, l := range lines {
		id, _ := strconv.Atoi(l)
		occur[id] = occur[id] + 1
	}
	var v1, nb1 int
	var v2, nb2 int
	var v3, nb3 int

	for k, v := range occur {
		if v > nb1 {
			v3 = v2
			nb3 = nb2
			v2 = v1
			nb2 = nb1
			v1 = k
			nb1 = v
		} else if v > nb2 {
			v3 = v2
			nb3 = nb2
			v2 = k
			nb2 = v
		} else if v > nb3 {
			v3 = k
			nb3 = v
		}

	}
	res = v1 * v2 * v3
	return res
}

func Part2(input string) int {
	input = strings.TrimSuffix(input, "\n")
	var lines = strings.Split(input, "\n")
	var res int
	var occur = map[int]int{}
	for _, l := range lines {
		id, _ := strconv.Atoi(l)
		occur[id] = occur[id] + 1
	}
	var v1, nb1 int
	var v2, nb2 int
	var v3, nb3 int
	nb1 = math.MaxInt
	nb2 = math.MaxInt
	nb3 = math.MaxInt
	for k, v := range occur {
		if v < nb1 {
			v3 = v2
			nb3 = nb2
			v2 = v1
			nb2 = nb1
			v1 = k
			nb1 = v
		} else if v < nb2 {
			v3 = v2
			nb3 = nb2
			v2 = k
			nb2 = v
		} else if v < nb3 {
			v3 = k
			nb3 = v
		}

	}
	res = v1 * v2 * v3
	return res
}

func main() {
	fmt.Println("--2026 day 01 solution--")
	var inputDay = utils.Input()
	start := time.Now()
	fmt.Println("part1: ", Part1(inputDay))
	fmt.Println(time.Since(start))

	start = time.Now()
	fmt.Println("part2: ", Part2(inputDay))
	fmt.Println(time.Since(start))
}
