package main

import (
	_ "embed"
	"fmt"
	"strings"
	"time"

	"github.com/pemoreau/advent-of-code/go/utils"
	"github.com/pemoreau/advent-of-code/go/utils/set"
)

//go:embed sample.txt
var inputTest string

func compatible(contraintes map[uint8]set.Set[int], letter uint8, position int) bool {
	for k, s := range contraintes {
		if k == letter {
			continue
		}
		if s.Contains(position) {
			return false
		}
	}
	return true
}

type pair struct {
	letter   uint8
	position int
}

func check(contraintes map[uint8]set.Set[int], n int) bool {
	var todo []pair
	for letter, positions := range contraintes {
		for p := range positions {
			todo = append(todo, pair{uint8(letter), p})
		}
	}
	for len(todo) > 0 {
		head := todo[0]
		todo = todo[1:]
		var letter = head.letter
		var p = head.position
		for p >= n {
			p -= n
			if compatible(contraintes, letter, p) {
				if p > n {
					//fmt.Printf("##### BINGO ##### p=%d n=%d\n", p, n)
				}
				contraintes[letter].Add(p)
				todo = append(todo, pair{letter, p})
			} else {
				return false
			}
		}
	}
	return true
}

func copyContraintes(contraintes map[uint8]set.Set[int]) map[uint8]set.Set[int] {
	var res = make(map[uint8]set.Set[int])
	for letter, positions := range contraintes {
		res[letter] = set.NewSet[int]()
		for p := range positions {
			res[letter].Add(p)
		}
	}
	return res
}

func nbInst(pattern string) int {
	var contraintes = make(map[uint8]set.Set[int])
	var letters = set.NewSet[uint8]()
	for i, letter := range pattern {
		if letter == '?' {
			continue
		}
		letters.Add(uint8(letter))
		if _, ok := contraintes[uint8(letter)]; !ok {
			contraintes[uint8(letter)] = set.NewSet[int]()
		}
		contraintes[uint8(letter)].Add(i)
	}

	for n := max(1, len(letters)); n <= len(pattern); n++ {
		// copy contraintes
		var copy = copyContraintes(contraintes)
		//fmt.Printf("%s n=%d -> \n", pattern, n)
		var ok = check(copy, n)
		if ok {
			return n
		}
	}
	fmt.Println("##### should not be there #####")
	return len(pattern)
}

func Part1(input string) int {
	input = strings.TrimSuffix(input, "\n")
	var lines = strings.Split(input, "\n")
	var res int
	for _, line := range lines {
		res += nbInst(line)
	}
	return res
}

func Part2(input string) int {
	input = strings.TrimSuffix(input, "\n")
	var line = strings.ReplaceAll(input, "\n", "")
	var res int
	res += nbInst(line)
	return res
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

// 8290 too high
