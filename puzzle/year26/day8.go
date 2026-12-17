package year26

import (
	"os"
	"regexp"
	"slices"
	"strconv"
)

type DayEight struct {
	input string
}

var inputRegex *regexp.Regexp

func init() {
	inputRegex = regexp.MustCompile(`Seed: (\w+)\nPassword start: (\d+)\nPassword length: (\d+)`)
}

func NewDayEight() *DayEight {
	bytes, _ := os.ReadFile("input/2026/day8.txt")
	input := string(bytes)

	return &DayEight{input}
}

func (d *DayEight) PartOne() any {
	matched := inputRegex.FindAllStringSubmatch(d.input, -1)

	seed := []byte(matched[0][1])
	start, _ := strconv.Atoi(matched[0][2])
	length, _ := strconv.Atoi(matched[0][3])

	return buildPassword(seed, start, length)
}

func (d *DayEight) PartTwo() any {
	matched := inputRegex.FindAllStringSubmatch(d.input, -1)

	seed := []byte(matched[0][1])
	start, _ := strconv.Atoi(matched[0][2])
	length, _ := strconv.Atoi(matched[0][3])

	offset := 100_000_000_000_000

	return buildPassword(seed, start+offset, length)
}

func buildPassword(seed []byte, start int, length int) string {
	totalSteps := 1
	seedSize := len(seed)

	var answerPos [2]int

	for {
		seedSize += totalSteps

		if seedSize >= (start + length) {
			offset := seedSize - 1 - (start + length - 2)
			start := offset + totalSteps - 1
			answerPos = [2]int{start, start + length - 1}

			break
		}

		totalSteps++
	}

	var password string

steps:
	for step := 1; step <= totalSteps; step++ {
		for _, char := range slices.Backward(seed[step-1 : step-1+step]) {
			seed = append(seed, char)

			if len(seed) > answerPos[1] {
				ans := seed[answerPos[0] : answerPos[1]+1]
				slices.Reverse(ans)
				password = string(ans)

				break steps
			}
		}
	}

	return password
}
