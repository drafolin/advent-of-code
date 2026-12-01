package day01

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

func Main() {
	f, err := os.ReadFile("day01/input")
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
	frequency := make(map[int]int)

	for _, line := range lines {
		n, _ := strconv.Atoi(line)

		if freq, ok := frequency[n]; ok {
			frequency[n] = freq + 1
		} else {
			frequency[n] = 1
		}
	}

	keys := slices.SortedFunc(maps.Keys(frequency), func(a, b int) int {
		return frequency[b] - frequency[a]
	})

	return keys[0] * keys[1] * keys[2]
}

func secondPart(lines []string) int {
	frequency := make(map[int]int)

	for _, line := range lines {
		n, _ := strconv.Atoi(line)

		if freq, ok := frequency[n]; ok {
			frequency[n] = freq + 1
		} else {
			frequency[n] = 1
		}
	}

	keys := slices.SortedFunc(maps.Keys(frequency), func(a, b int) int {
		return frequency[a] - frequency[b]
	})

	return keys[0] * keys[1] * keys[2]
}
