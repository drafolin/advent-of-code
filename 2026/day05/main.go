package day05

import (
	"fmt"
	"maps"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func Main() {
	f, err := os.ReadFile("day05/input")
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

type buttonType int

const (
	buttonTypeInput buttonType = iota
	buttonTypeMultiply
	buttonTypeDivide
	buttonTypeReplace
	buttonTypeOctal
	buttonTypeBackspace
)

var buttonTypeRegexMap map[buttonType]*regexp.Regexp = map[buttonType]*regexp.Regexp{
	buttonTypeInput:     regexp.MustCompile(`\[(\d)\]`),
	buttonTypeMultiply:  regexp.MustCompile(`\[\*(\d)\]`),
	buttonTypeDivide:    regexp.MustCompile(`\[\/(\d)\]`),
	buttonTypeReplace:   regexp.MustCompile(`\[(\d)->(\d)\]`),
	buttonTypeOctal:     regexp.MustCompile(`\[oct\]`),
	buttonTypeBackspace: regexp.MustCompile(`\[bksp\]`),
}

type button struct {
	t buttonType
	a int
	b int
}

func (b *button) press(in string) string {
	switch b.t {
	case buttonTypeInput:
		if in == "0" {
			in = ""
		}
		return fmt.Sprintf("%s%d", in, b.a)
	case buttonTypeMultiply:
		inNum, _ := strconv.Atoi(in)
		return fmt.Sprintf("%d", inNum*b.a)
	case buttonTypeDivide:
		inNum, _ := strconv.Atoi(in)
		return fmt.Sprintf("%d", inNum/b.a)
	case buttonTypeReplace:
		if in == "" {
			in = "0"
		}
		return strings.ReplaceAll(in, fmt.Sprint(b.a), fmt.Sprint(b.b))
	case buttonTypeOctal:
		inNum, _ := strconv.Atoi(in)
		return fmt.Sprintf("%o", inNum)
	case buttonTypeBackspace:
		if len(in) == 0 {
			return ""
		}
		return in[:len(in)-1]
	default:
		panic("unexpected type " + fmt.Sprint(b.t))
	}
}

func parseButton(in string) *button {
	for t, regex := range buttonTypeRegexMap {
		if match := regex.FindStringSubmatch(in); match != nil {
			button := new(button)
			button.t = t
			if len(match) >= 2 {
				button.a, _ = strconv.Atoi(match[1])
			}
			if len(match) >= 3 {
				button.b, _ = strconv.Atoi(match[2])
			}

			return button
		}
	}

	panic("unrecognized button: " + in)
}

func parseButtons(in []string) (buttons []*button) {
	for _, in := range in {
		buttons = append(buttons, parseButton(in))
	}

	return
}

func firstPart(lines []string) int {
	inputs := strings.Split(lines[0], " ")
	buttons := parseButtons(inputs)

	res := 0

	results := make(map[int]struct{})

	for _, button1 := range append(buttons, nil) {
		for _, button2 := range append(buttons, nil) {
			for _, button3 := range append(buttons, nil) {
				input := ""
				if button1 != nil {
					input = button1.press(input)
				}
				if button2 != nil {
					input = button2.press(input)
				}
				if button3 != nil {
					input = button3.press(input)
				}

				res, _ := strconv.Atoi(input)

				results[res] = struct{}{}
			}
		}
	}

	for result, _ := range results {
		res += result
	}

	return res
}

func secondPart(lines []string) int {
	inputs := strings.Split(lines[0], " ")
	buttons := parseButtons(inputs)

	res := 0

	results := map[int]struct{}{0: {}}
	heads := map[int]struct{}{0: {}}

	for len(heads) > 0 {
		keys := maps.Keys(heads)
		heads = make(map[int]struct{})
		for in := range keys {
			stringRep := fmt.Sprint(in)
			for _, button := range buttons {
				resStringRep := button.press(stringRep)
				if len(resStringRep) > 4 {
					continue
				}

				res, _ := strconv.Atoi(resStringRep)
				if _, ok := results[res]; !ok {
					results[res] = struct{}{}
					heads[res] = struct{}{}
				}
			}
		}
	}

	for result, _ := range results {
		res += result
	}

	return res
}
