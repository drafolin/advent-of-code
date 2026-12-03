package day03

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/drafolin/advent-of-code/2026/utils"
)

func Main() {
	f, err := os.ReadFile("day03/input")
	if err != nil {
		panic(err)
	}

	s := string(f)
	s = s[:len(s)-1]
	lines := strings.Split(s, "\n")

	timeStart := time.Now()
	res := firstPart(lines)
	timeEnd := time.Now()
	fmt.Println("Part 1 took ", timeEnd.Sub(timeStart))
	fmt.Println("Part 1 solution: ", res)

	timeStart = time.Now()
	res = secondPart(lines)
	timeEnd = time.Now()
	fmt.Println("Part 2 took ", timeEnd.Sub(timeStart))
	fmt.Println("Part 2 solution: ", res)
}

func firstPart(lines []string) int {
	grid := utils.Grid(lines)

	coords := make([]utils.Coordinate, 0)

	for y, line := range grid {
		for x, char := range line {
			if char == '#' {
				coords = append(coords, utils.Coordinate{X: x, Y: y})
			}
		}
	}

	res := 0
	for i, a := range coords {
		for _, c := range coords[i+1:] {
			deltaX, deltaY := c.X-a.X, c.Y-a.Y
			if deltaX != deltaY {
				continue
			}

			b := utils.Coordinate{X: a.X, Y: c.Y}
			d := utils.Coordinate{X: c.X, Y: a.Y}

			if grid.At(a) == '#' &&
				grid.At(b) == '#' &&
				grid.At(c) == '#' &&
				grid.At(d) == '#' {
				res++
			}
		}
	}

	return res
}

func isInteger(val float64) bool {
	return val == float64(int(val))
}

func secondPart(lines []string) int {
	grid := utils.Grid(lines)

	coords := make([]utils.Coordinate, 0)

	for y, line := range grid {
		for x, char := range line {
			if char == '#' {
				coords = append(coords, utils.Coordinate{X: x, Y: y})
			}
		}
	}

	res := 0
	for i, a := range coords {
		for _, c := range coords[i+1:] {
			deltaX, deltaY := c.X-a.X, c.Y-a.Y

			if (deltaX+deltaY)%2 != 0 {
				// if dx and dy don't have the same parity then the remaining corners wont be int
				continue
			}

			if deltaX == 0 && deltaY == 0 {
				continue
			}

			dx, dy := float32(deltaX), float32(deltaY)

			midPointX, midPointY := float32(a.X)+dx/2, float32(a.Y)+dy/2

			//use Vectorial Calculus
			b := utils.Coordinate{X: int(midPointX - dy/2), Y: int(midPointY + dx/2)}
			d := utils.Coordinate{X: int(midPointX + dy/2), Y: int(midPointY - dx/2)}

			if !b.In(grid) || !d.In(grid) {
				continue
			}

			if grid.At(a) == '#' &&
				grid.At(b) == '#' &&
				grid.At(c) == '#' &&
				grid.At(d) == '#' {
				res++
			}
		}
	}

	return res / 2 // because each square is detected thru both its diagonals
}
