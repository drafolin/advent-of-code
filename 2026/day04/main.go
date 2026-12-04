package day04

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
)

func Main() {
	f, err := os.ReadFile("day04/input")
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
	res := 0
linesLoop:
	for _, line := range lines {
	patternSize:
		for size := 1; size <= len(line); size++ {
			pattern := slices.Repeat([]rune{'?'}, size)

			for i, char := range line {
				if char == '?' {
					continue
				}

				patternIndex := i % size

				if pattern[patternIndex] == '?' {
					pattern[patternIndex] = char
				} else if pattern[patternIndex] != char {
					continue patternSize
				}
			}

			res += size
			continue linesLoop
		}
	}

	return res
}

func secondPart(lines []string) int {
	data := strings.Join(lines, "")
patternSize:
	for size := 1; size <= len(data); size++ {
		pattern := slices.Repeat([]rune{'?'}, size)

		for i, char := range data {
			if char == '?' {
				continue
			}

			patternIndex := i % size

			if pattern[patternIndex] == '?' {
				pattern[patternIndex] = char
			} else if pattern[patternIndex] != char {
				continue patternSize
			}
		}

		return size
	}
	return 0
}
