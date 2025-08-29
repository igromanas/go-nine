package main

import (
	"math/rand"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	TEST_VAL = 3
	ZERO_VAL = 0
	NEG_VAL  = -10
)

// TestGenerateRandomElements
func TestGenerateRandomElementsWhenOk(t *testing.T) {
	size := TEST_VAL
	actualSlice := generateRandomElements(size)
	require.NotNil(t, actualSlice)
	assert.Len(t, actualSlice, size)
}

func TestGenerateRandomElementsIncorrectSize(t *testing.T) {
	size := ZERO_VAL
	actualSlice := generateRandomElements(size)
	require.Nil(t, actualSlice)

	size = NEG_VAL
	actualSlice = generateRandomElements(size)
	require.Nil(t, actualSlice)
}

// TestGenerateRandomElements
type test struct {
	data []int
	max  int
}

func TestMaximumWhenOk(t *testing.T) {
	tests := []test{
		{
			data: []int{0, 1, 1000},
			max:  1000,
		},
		{
			data: []int{1, 1},
			max:  1,
		},
		{
			data: []int{-10, -5, -2, -5, -2, 0},
			max:  0,
		},
		{
			data: []int{100},
			max:  100,
		},
	}

	for _, v := range tests {
		assert.Equal(t, v.max, maximum(v.data))
	}
}

func TestMaximumNilData(t *testing.T) {
	var data []int
	assert.Panics(t, func() { maximum(data) })
}

func TestMaximumAndMaxChunks(t *testing.T) {
	data := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	max := slices.Max(data)
	assert.Equal(t, max, maxChunks(data))
	assert.Equal(t, max, maximum(data))

	rnd := rand.NewSource(time.Now().Unix())
	for i := range len(data) {
		data[i] = int(rnd.Int63())
	}
	max = slices.Max(data)
	assert.Equal(t, max, maxChunks(data))
	assert.Equal(t, max, maximum(data))
}
