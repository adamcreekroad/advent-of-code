package puzzle

import (
	"errors"
	"fmt"
	"os"

	"github.com/adamcreekroad/advent-of-code/puzzle/year25"
	"github.com/adamcreekroad/advent-of-code/puzzle/year26"
)

type PuzzleYear interface {
	NewDayOne() *Puzzle
}

type Puzzle interface {
	PartOne() any
	PartTwo() any
}

func NewDay(year int, day int) Puzzle {
	var handler Puzzle

	switch year {
	case 25:
		switch day {
		case 1:
			handler = year25.NewDayOne()
		case 2:
			handler = year25.NewDayTwo()
		case 3:
			handler = year25.NewDayThree()
		case 4:
			handler = year25.NewDayFour()
		case 5:
			handler = year25.NewDayFive()
		default:
			panic("Invalid day provided")
		}
	case 26:
		switch day {
		case 1:
			handler = year26.NewDayOne()
		case 2:
			handler = year26.NewDayTwo()
		case 3:
			handler = year26.NewDayThree()
		case 5:
			handler = year26.NewDayFive()
		case 6:
			handler = year26.NewDaySix()
		case 8:
			handler = year26.NewDayEight()
		default:
			panic("Invalid day provided")
		}
	default:
		panic("Invalid year provided")
	}

	return handler
}

func AddDay(year int, day int) {

	dayWord := [12]string{
		"One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten", "Eleven", "Twelve",
	}[day-1]

	body := fmt.Sprintf(`package year%d

import "os"

type Day%s struct {
	input string
}

func NewDay%s() *Day%s {
	bytes, _ := os.ReadFile("input/20%d/day%d.txt")
	input := string(bytes)

	return &Day%s{input}
}

func (d *Day%s) PartOne() any {
	return 0
}

func (d *Day%s) PartTwo() any {
	return 0
}
	`, year, dayWord, dayWord, dayWord, year, day, dayWord, dayWord, dayWord)

	fileName := fmt.Sprintf("./puzzle/year%d/day%d.go", year, day)
	if _, err := os.Stat(fileName); errors.Is(err, os.ErrNotExist) {
		os.WriteFile(fileName, []byte(body), 0664)
	}

	testBody := fmt.Sprintf(`package year%d

import "testing"

func TestDay%sPartOne(t *testing.T) {
	input := ""
	day := &Day%s{input}

	expected := -1
	result := day.PartOne()

	if result != expected {
		t.Errorf("Expected %%v, got: %%v", expected, result)
	}
}

func TestDay%sPartTwo(t *testing.T) {
	input := ""
	day := &Day%s{input}

	expected := -1
	result := day.PartTwo()

	if result != expected {
		t.Errorf("Expected %%v, got: %%v", expected, result)
	}
}
	`, year, dayWord, dayWord, dayWord, dayWord)
	testFileName := fmt.Sprintf("./puzzle/year%d/day%d_test.go", year, day)
	if _, err := os.Stat(testFileName); errors.Is(err, os.ErrNotExist) {
		os.WriteFile(testFileName, []byte(testBody), 0664)
	}
}
