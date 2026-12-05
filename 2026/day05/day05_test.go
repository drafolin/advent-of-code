package day05

import (
	"strings"
	"testing"
)

const testString = `[9] [*9] [/2] [1->9] [oct] [bksp]`

func TestPart1(t *testing.T) {
	const expected = 4268
	lines := strings.Split(testString, "\n")
	res := firstPart(lines)

	if res != expected {
		t.Errorf("First part is %d, expected %d", res, expected)
	}
}

func TestPart2(t *testing.T) {
	const expected = 35332647
	lines := strings.Split(testString, "\n")
	res := secondPart(lines)

	if res != expected {
		t.Errorf("Second part is %d, expected %d", res, expected)
	}
}
