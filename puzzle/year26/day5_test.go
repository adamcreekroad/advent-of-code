package year26

import "testing"

func TestDayFivePartOne(t *testing.T) {
	input := "[9] [*9] [/2] [1->9] [oct] [bksp]"
	day := &DayFive{input}

	result := day.PartOne()

	if result != 4268 {
		t.Errorf("Expected 4268, got: %v", result)
	}
}
