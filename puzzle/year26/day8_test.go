package year26

import "testing"

func TestDayEightPartOne(t *testing.T) {
	input := `Seed: abcde
Password start: 60
Password length: 8`
	day := &DayEight{input}

	expected := "dceacbed"
	result := day.PartOne()

	if result != expected {
		t.Errorf("Expected %v, got: %v", expected, result)
	}
}

func TestDayEightPartTwo(t *testing.T) {
	input := `Seed: abcde
Password start: 60
Password length: 8`
	day := &DayEight{input}

	expected := "edebcaac"
	result := day.PartTwo()

	if result != expected {
		t.Errorf("Expected %v, got: %v", expected, result)
	}
}

