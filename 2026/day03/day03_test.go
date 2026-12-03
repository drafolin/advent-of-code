package day03

import (
	"strings"
	"testing"
)

func TestPart1(t *testing.T) {
	var testStrings = map[string]int{
		`#...#
.....
.....
.....
#...#`: 1,
		`.#..#
.....
.....
.#..#
.....`: 1,
		`.....
.....
.##..
.##..
.....`: 1,
		`#.###
.##.#
##.##
.#.#.
.##.#`: 1,
		`#..#
.##.
.##.
#..#`: 2,
		`#...#
.....
..#.#
.....
#.#.#`: 2,
		`#...#..
.......
..#...#
.......
#...#..
.......
..#...#`: 2,
		`.##..
.##.#
.....
#.##.
..##.`: 2,
		`#.#.#
.....
#.#.#
.....
#.#.#`: 5,
		`#####
#####
#####
#####
#####`: 30,
	}

	for input, expected := range testStrings {
		lines := strings.Split(input, "\n")
		res := firstPart(lines)

		if res != expected {
			t.Errorf("First part is %d, expected %d", res, expected)
		}
	}
}

func TestPart2(t *testing.T) {
	var testStrings = map[string]int{
		`#...#
.....
.....
.....
#...#`: 1,
		`.#...
....#
.....
#....
...#.`: 1,
		`..#..
.....
#...#
.....
..#..`: 1,
		`....#..
.......
#......
.......
......#
.......
..#....`: 1,
		`#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`: 6,
		`..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`: 6,
		`#.###
.##.#
##.##
.#.#.
.##.#`: 5,
		`#######
#######
#######
#######
#######
#######
#######`: 196,
	}

	for input, expected := range testStrings {
		lines := strings.Split(input, "\n")
		res := secondPart(lines)

		if res != expected {
			t.Errorf("Second part is %d, expected %d", res, expected)
		}
	}
}
