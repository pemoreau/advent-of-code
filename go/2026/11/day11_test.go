package main

import (
	"testing"

	"github.com/pemoreau/advent-of-code/go/utils"
)

func TestPart(t *testing.T) {
	var sample = inputTest
	var tests = []utils.Test[string, int]{
		{Func: Part1, Input: sample, Expected: 3545},
		{Func: Part2, Input: sample, Expected: 40},
		//
		{Func: Part1, Input: utils.Input(), Expected: 309390566},
		{Func: Part2, Input: utils.Input(), Expected: 235077761236140},
	}
	utils.TestPart(t, tests)
}

func BenchmarkPart1(b *testing.B) {
	var inputDay = utils.Input()
	for range b.N {
		Part1(inputDay)
	}
}
func BenchmarkPart2(b *testing.B) {
	var inputDay = utils.Input()
	for range b.N {
		Part2(inputDay)
	}
}
