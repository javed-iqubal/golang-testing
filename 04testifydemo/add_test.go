package testifydemo

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAdd_WithTestify(t *testing.T) {

	result := Add(2, 4)
	assert.Equal(t, result, 6)

}
