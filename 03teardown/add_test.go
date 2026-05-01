package teardown

import (
	"fmt"
	"testing"
)

func Setup() (int, int) {
	return 2, 3
}

func tearDown() {
	// cleanup activity
	fmt.Println("tearDown()")

}

func TestAdd_WithSetup(t *testing.T) {
	data1, data2 := Setup()

	defer tearDown()

	if result := Add(data1, data2); result != 5 {
		t.Fail()
	}

}
