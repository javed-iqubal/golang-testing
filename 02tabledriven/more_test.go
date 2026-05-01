package tabledriven

import (
	"testing"
)

// Multiple possibilities
func TestAdd_TableDriven(t *testing.T) {

	tests := []struct {
		name     string
		a, b     int
		expected int
	}{
		{"positive number", 2, 3, 5},
		{"zero", 0, 0, 0},
		{"negative number", -5, -10, -15},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if result := Add(test.a, test.b); result != test.expected {
				t.Errorf("add(%d,%d) = %d, want %d", test.a, test.b, result, test.expected)
			}
		})
	}
}
