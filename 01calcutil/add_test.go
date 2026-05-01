package calcutil

import "testing"

func TestAdd(t *testing.T) {
	result := Add(1, 2)
	// result := Add(3, 2)	// failed case

	if result != 3 {

		t.Errorf("Add(1,2) = %d; want %d", result, 3)
	}

}
