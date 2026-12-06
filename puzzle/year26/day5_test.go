package year26

import "testing"

func TestDayFivePartOne(t *testing.T) {
	input := "[9] [*9] [/2] [1->9] [oct] [bksp]"
	day := &DayFive{input}

	expected := 4268
	result := day.PartOne()

	if result != expected {
		t.Errorf("Expected %v, got: %v", expected, result)
	}
}

func TestDayFivePartTwo(t *testing.T) {
	input := "[9] [*9] [/2] [1->9] [oct] [bksp]"
	day := &DayFive{input}

	expected := 35332647
	result := day.PartTwo()

	if result != expected {
		t.Errorf("Expected %v, got: %v", expected, result)
	}
}
