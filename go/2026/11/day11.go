package main

import (
	_ "embed"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/pemoreau/advent-of-code/go/utils"
	"github.com/pemoreau/advent-of-code/go/utils/interval"
)

//go:embed sample.txt
var inputTest string

const (
	GT = '>'
	LT = '<'
)

type Instruction struct {
	sign      int
	delta     int
	condition uint8
	value     int
}

func (i Instruction) String() string {
	if i.condition == 0 {
		return fmt.Sprintf("acc = %d*acc + %d", i.sign, i.delta)
	}
	return fmt.Sprintf("acc = %d*acc + %d if acc %c %d", i.sign, i.delta, i.condition, i.value)
}

func parse(input string) []Instruction {
	input = strings.TrimSuffix(input, "\n")
	var lines = strings.Split(input, "\n")
	var res []Instruction
	for _, line := range lines {
		var delta, value int
		var condition uint8
		var inst Instruction
		if _, err := fmt.Sscanf(line, "acc = acc + %d if acc %c %d", &delta, &condition, &value); err == nil {
			inst = Instruction{1, delta, condition, value}
		} else if _, err := fmt.Sscanf(line, "acc = %d - acc if acc %c %d", &delta, &condition, &value); err == nil {
			inst = Instruction{-1, delta, condition, value}
		} else if _, err := fmt.Sscanf(line, "acc = acc + %d", &delta); err == nil {
			inst = Instruction{sign: 1, delta: delta}
		} else if _, err := fmt.Sscanf(line, "acc = %d - acc", &delta); err == nil {
			inst = Instruction{sign: -1, delta: delta}
		}
		res = append(res, inst)
	}
	return res
}

func interp(acc int, inst Instruction) int {
	var condition = true
	if inst.condition == '<' {
		condition = (acc < inst.value)
	} else if inst.condition == '>' {
		condition = (acc > inst.value)
	}

	if condition {
		return inst.sign*acc + inst.delta
	}
	return acc
}

func Part1(input string) int {
	var l = parse(input)
	var acc = 2026
	for _, inst := range l {
		acc = interp(acc, inst)
	}
	return acc
}

func reverse(acc interval.Interval, inst Instruction) []interval.Interval {
	// acc = sign*antecedent + delta
	// => antecedent = (acc-delta)/sign
	// var antecedent1 = (acc.Min - inst.delta) * inst.sign
	// var antecedent2 = (acc.Max - inst.delta) * inst.sign
	// antecedent1, antecedent2 = min(antecedent1, antecedent2), max(antecedent1, antecedent2)

	var res []interval.Interval
	var inter1, inter2 interval.Interval
	// inter1 = interval.Interval{antecedent1, antecedent2}
	var delta = interval.Interval{inst.delta, inst.delta}
	var sign = interval.Interval{inst.sign, inst.sign}
	inter1 = acc.Sub(delta).Mul(sign)

	if inst.condition == 0 {
		res = append(res, inter1)
	} else if inst.condition == '<' {
		if inter3 := acc.Inter(interval.Interval{inst.value, math.MaxInt}); !inter3.IsEmpty() {
			res = append(res, inter3)
		}

		if inter2 = inter1.Inter(interval.Interval{math.MinInt, inst.value - 1}); inter2 != interval.Empty() {
			res = append(res, inter2)
		}
	} else if inst.condition == '>' {
		if inter3 := acc.Inter(interval.Interval{math.MinInt, inst.value}); !inter3.IsEmpty() {
			res = append(res, inter3)
		}
		if inter2 = inter1.Inter(interval.Interval{inst.value + 1, math.MaxInt}); inter2 != interval.Empty() {
			res = append(res, inter2)
		}
	}
	return res
}

func reverseFreeSpace(acc interval.FreeSpace, inst Instruction) interval.FreeSpace {
	var res = interval.FreeSpace{}
	for i := 0; i < acc.Len(); i++ {
		var rev = reverse(acc.Get(i), inst)
		for _, inter := range rev {
			res.Add(inter)
		}
		// fmt.Printf("reverseFreeSpace: from %v got %v\n", acc.Get(i), rev)
	}
	return res
}

func Part2(input string) int {
	var l = parse(input)

	var acc = interval.FreeSpace{}
	acc.Add(interval.Interval{2026, 2026})
	fmt.Printf("freespace = %v\n", acc)
	for index := len(l) - 1; index >= 0; index-- {
		// fmt.Printf("antecedent: %v\n", l[index])
		acc = reverseFreeSpace(acc, l[index])
		// fmt.Printf("freespace = %v\n", acc)
		acc.Merge()
		fmt.Printf("index=%d #freespace = %d\n", index, acc.Cardinality())
	}
	// fmt.Printf("freespace = %v\n", acc)
	// for _, inst := range l {
	// 	acc = interp(acc, inst)
	// }

	return acc.Cardinality()
}

func main() {
	fmt.Println("--2026 day 11 solution--")
	var inputDay = utils.Input()
	start := time.Now()
	fmt.Println("part1: ", Part1(inputDay))
	fmt.Println(time.Since(start))

	start = time.Now()
	fmt.Println("part2: ", Part2(inputDay))
	fmt.Println(time.Since(start))
}
