package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	testSuite := []struct {
		size              int
		returnedSliceSize int
	}{
		{-1, 0},
		{0, 0},
		{3, 3},
	}

	for _, testRecord := range testSuite {
		assert.Len(t, generateRandomElements(testRecord.size), testRecord.returnedSliceSize)
	}
}

func TestMaximum(t *testing.T) {
	testSuite := []struct {
		slice   []int
		maxElem int
	}{
		{
			[]int{}, 0},
		{
			[]int{3}, 3},
		{
			[]int{5, 2, 7, 1, 2}, 7},
	}

	for _, testRecord := range testSuite {
		assert.Equal(t, testRecord.maxElem, maximum(testRecord.slice))
	}
}
