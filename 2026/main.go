package main

import (
	"os"

	"github.com/drafolin/advent-of-code/2026/day01"
	"github.com/drafolin/advent-of-code/2026/day02"
	"github.com/drafolin/advent-of-code/2026/day03"
	"github.com/drafolin/advent-of-code/2026/day04"
	"github.com/drafolin/advent-of-code/2026/day05"
)

func main() {
	day := os.Args[1]

	switch day {
	case "day01":
		day01.Main()
	case "day02":
		day02.Main()
	case "day03":
		day03.Main()
	case "day04":
		day04.Main()
	case "day05":
		day05.Main()
	default:
		panic("unknown day")
	}
}
