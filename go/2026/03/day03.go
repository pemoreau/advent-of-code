package main

import (
	_ "embed"
	"fmt"
	"math"
	"time"

	"github.com/pemoreau/advent-of-code/go/utils"
	"github.com/pemoreau/advent-of-code/go/utils/game2d"
	"github.com/pemoreau/advent-of-code/go/utils/set"
)

//go:embed sample.txt
var inputTest string

func Part1(input string) int {
	var res int
	var grid = game2d.BuildMatrixCharFromString(input)
	for i := range grid.LenX() {
		for j := range grid.LenY() {
			if grid.Get(i, j) == '#' {
				for k := 1; k < max(grid.LenX(), grid.LenY()); k++ {
					if grid.IsValidPos(game2d.Pos{i + k, j + k}) && grid.Get(i+k, j) == '#' && grid.Get(i, j+k) == '#' && grid.Get(i+k, j+k) == '#' {
						res++
					}
				}
			}
		}
	}
	return res
}

type Box struct {
	X, Y, dx, dy int
}

func minPos(a, b, c, d game2d.Pos) game2d.Pos {
	var res = game2d.Pos{math.MaxInt, math.MaxInt}
	for _, p := range []game2d.Pos{a, b, c, d} {
		if p.X <= res.X && p.Y <= res.Y {
			res = p
		}
	}
	return res
}

func Part2(input string) int {
	var res int
	var grid = game2d.BuildMatrixCharFromString(input)
	var set = set.NewSet[Box]()
	for i := range grid.LenX() {
		for j := range grid.LenY() {
			var p1 = game2d.Pos{i, j}
			if grid.GetPos(p1) == '#' {
				for k := 1; k < max(grid.LenX(), grid.LenY()); k++ {
					for dx := range k + 1 {
						for dy := range k + 1 {
							if dx+dy == k {
								// var delta1 = game2d.Pos{dx, dy}
								var p2 = p1.Add(game2d.Pos{dx, dy})
								var p3 = p2.Add(game2d.Pos{-dy, dx})
								var p4 = p3.Add(game2d.Pos{-dx, -dy})
								if grid.IsValidPos(p2) && grid.IsValidPos(p3) && grid.IsValidPos(p4) {
									if grid.GetPos(p2) == '#' && grid.GetPos(p3) == '#' && grid.GetPos(p4) == '#' {
										fmt.Printf("x=%d y=%d %c k=%d dx=%d dy=%d %v %v %v %v\n", i, j, grid.Get(i, j), k, dx, dy, p1, p2, p3, p4)
										res++
										var minPos = minPos(p1, p2, p3, p4)
										if dx > 0 {
											set.Add(Box{minPos.X, minPos.Y, dx, dy})
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return len(set)
	// return res
}

func main() {
	fmt.Println("--2026 day 03 solution--")
	var inputDay = utils.Input()
	start := time.Now()
	fmt.Println("part1: ", Part1(inputDay))
	fmt.Println(time.Since(start))

	start = time.Now()
	fmt.Println("part2: ", Part2(inputDay))
	fmt.Println(time.Since(start))
}

// 968 too low
