package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	assert.Len(t, generateRandomElements(SIZE), SIZE)
}

func TestMaximum(t *testing.T) {
	testSuite := []struct {
		slice   []int
		maxElem int
	}{
		{
			[]int{}, -1},
		{
			[]int{3}, 3},
		{
			[]int{5, 2, 7, 1, 2}, 7},
	}

	for _, testRecord := range testSuite {
		assert.Equal(t, testRecord.maxElem, maximum(testRecord.slice))
	}
}
