package main

import (
	"testing"

	"github.com/pemoreau/advent-of-code/go/utils"
)

func TestPart(t *testing.T) {
	var sample = utils.Dedent(`
              57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
			`)

	var tests = []utils.Test[string, int]{
		{Func: Part1, Input: sample, Expected: 186276},
		{Func: Part2, Input: sample, Expected: 193050},
		//
		{Func: Part1, Input: utils.Input(), Expected: 39288496},
		{Func: Part2, Input: utils.Input(), Expected: 102181716},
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
