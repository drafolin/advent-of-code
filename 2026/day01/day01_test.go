package day01

import (
	"strings"
	"testing"
)

const testString = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestPart1(t *testing.T) {
	expected := 186276
	lines := strings.Split(testString, "\n")
	res := firstPart(lines)

	if res != expected {
		t.Errorf("First part is %d, expected %d", res, expected)
	}
}

func TestPart2(t *testing.T) {
	expected := 193050
	lines := strings.Split(testString, "\n")
	res := secondPart(lines)

	if res != expected {
		t.Errorf("Second part is %d, expected %d", res, expected)
	}
}
