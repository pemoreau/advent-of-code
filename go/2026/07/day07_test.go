package main

import (
	"testing"

	"github.com/pemoreau/advent-of-code/go/utils"
)

func TestPart(t *testing.T) {
	var sample = inputTest
	var tests = []utils.Test[string, string]{
		{Func: Part1, Input: sample, Expected: "10185,13797"},
		//
		{Func: Part1, Input: utils.Input(), Expected: "14998,12951"},
		{Func: Part2, Input: utils.Input(), Expected: "-1,-1"},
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
