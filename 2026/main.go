package main

import (
	"os"

	"github.com/drafolin/advent-of-code/2026/day01"
)

func main() {
	day := os.Args[1]

	switch day {
	case "day01":
		day01.Main()
	default:
		panic("unknown day")
	}
}
