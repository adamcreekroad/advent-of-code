package year26

import "testing"

func TestDaySixPartOne(t *testing.T) {
	input := `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`
	day := &DaySix{input}

	expected := 6
	result := day.PartOne()

	if result != expected {
		t.Errorf("Expected %v, got: %v", expected, result)
	}
}

// func TestDaySixPartTwo(t *testing.T) {
// 	input := "[9] [*9] [/2] [1->9] [oct] [bksp]"
// 	day := &DaySix{input}
//
// 	expected := 35332647
// 	result := day.PartTwo()
//
// 	if result != expected {
// 		t.Errorf("Expected %v, got: %v", expected, result)
// 	}
// }
