package year26

import (
	"os"
	"regexp"
	"strconv"
	"strings"
)

type DayFive struct {
	input string
}

func NewDayFive() *DayFive {
	bytes, _ := os.ReadFile("input/2026/day5.txt")
	input := string(bytes)

	return &DayFive{input}
}

func (d *DayFive) PartOne() any {
	sum := 0
	numbers := map[int]bool{}
	buttons := parseButtons(d.input)

	for _, button1 := range buttons {
		number := pressButton(button1, 0)

		for _, button2 := range buttons {
			number2 := pressButton(button2, number)

			for _, button3 := range buttons {
				number3 := pressButton(button3, number2)

				if _, exists := numbers[number3]; !exists {
					numbers[number3] = true
					sum += number3
				}
			}
		}
	}

	return sum
}

func (d *DayFive) PartTwo() any {
	sum := 0
	numbers := map[int]bool{}
	branches := map[string]bool{}
	buttons := parseButtons(d.input)

	for _, button1 := range buttons {
		pressButtonRecursive(button1, 0, buttons, &sum, numbers, branches)
	}

	return sum
}

func parseButtons(buttonsString string) []string {
	buttonRegex := regexp.MustCompile(`\[([^\[\]]*)\]\s*`)

	buttons := []string{}

	for _, match := range buttonRegex.FindAllStringSubmatch(buttonsString, -1) {
		buttons = append(buttons, match[1])
	}

	return buttons
}

func pressButtonRecursive(
	button string, number int, buttons []string, sum *int, numbers map[int]bool, branches map[string]bool,
) {
	newNumber := pressButton(button, number)
	if newNumber > 9999 {
		newNumber = number
	}

	if _, exists := numbers[newNumber]; !exists {
		numbers[newNumber] = true
		*sum += newNumber
	}

	for _, nextButton := range buttons {
		branch := strconv.Itoa(newNumber) + "|" + nextButton
		if _, exists := branches[branch]; exists {
			continue
		} else {
			branches[branch] = true
		}
		pressButtonRecursive(nextButton, newNumber, buttons, sum, numbers, branches)
	}
}

func pressButton(button string, number int) int {
	var numberMod int

	switch {
	case button == "oct":
		octalString := strconv.FormatInt(int64(number), 8)
		n, _ := strconv.ParseInt(octalString, 10, 64)
		numberMod = int(n)
	case button == "bksp":
		if number < 10 {
			numberMod = 0
		} else {
			numberString := strconv.Itoa(number)
			numberString = numberString[0 : len(numberString)-1]
			n, _ := strconv.Atoi(numberString)
			numberMod = int(n)
		}
	case string(button[0]) == "*":
		factor, _ := strconv.Atoi(string(button[1]))

		numberMod = number * factor
	case string(button[0]) == "/":
		divisor, _ := strconv.Atoi(string(button[1]))

		numberMod = number / divisor
	case len(button) > 2 && button[1:3] == "->":
		numberString := strconv.Itoa(number)
		stringMod := strings.ReplaceAll(numberString, string(button[0]), string(button[3]))

		n, _ := strconv.Atoi(stringMod)
		numberMod = int(n)
	default:
		if number == 0 {
			n, _ := strconv.Atoi(button)

			numberMod = n
		} else {
			numberString := strconv.Itoa(number)
			n, _ := strconv.Atoi(numberString + button)
			numberMod = int(n)
		}
	}

	return numberMod
}
