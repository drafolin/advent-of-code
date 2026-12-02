package day02

import (
	"strings"
	"testing"
)

func TestPart1(t *testing.T) {
	var testStrings = map[string]int{
		`obbvb`:  16,
		`roygbv`: 11,
		`vbgyor`: 30,
		`vvvvvv`: 35,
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
		`rybryb`:             32,
		`vrvbvg`:             33,
		`groovyyoyo`:         55,
		`roygbvroygbvroygbv`: 103,
	}

	for input, expected := range testStrings {
		lines := strings.Split(input, "\n")
		res := secondPart(lines)

		if res != expected {
			t.Errorf("Second part is %d, expected %d", res, expected)
		}
	}
}
