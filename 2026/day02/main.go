package day02

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func Main() {
	f, err := os.ReadFile("day02/input")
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

var order = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

var chars = []rune{'r', 'o', 'y', 'g', 'b', 'v'}
var charCount = len(chars)

func firstPart(lines []string) int {
	distance := 0
	for _, char := range lines[0] {
		seqPos := distance % charCount
		newSeqPos := order[char]

		if newSeqPos == seqPos {
			distance += charCount
		} else {
			distance += (newSeqPos - seqPos + charCount) % charCount
		}
	}

	return distance
}

func secondPart(lines []string) int {
	distance := 0
	counts := make(map[rune]int)
	for _, char := range lines[0] {
		counts[char] = counts[char] + 1
	}

	char := 'r'

	for {
		distance += counts[char] * charCount

		distancePenalty := 0
		for {
			newCharIndex := order[char] - 1
			if newCharIndex < 0 {
				newCharIndex += charCount
			}
			char = chars[newCharIndex]
			distancePenalty++

			if char == 'r' {
				return distance
			}

			if counts[char] != 0 {
				break
			}
		}

		distance -= distancePenalty
	}
}
