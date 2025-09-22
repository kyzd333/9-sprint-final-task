package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		fmt.Println("size should be positive int")
		return []int{}
	}

	result := make([]int, size)

	for i := range result {
		result[i] = rand.Int()
	}
	return result
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	switch len(data) {
	case 0:
		fmt.Println("can't find maximum in empty slice")
		return 0
	case 1:
		return data[0]
	}

	max := data[0]
	for i := 1; i < len(data); i++ {
		if data[i] > max {
			max = data[i]
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	dataLen := len(data)
	switch dataLen {
	case 0:
		fmt.Println("can't find maximum in empty slice")
		return 0
	case 1:
		return data[0]
	}

	if dataLen%CHUNKS != 0 {
		fmt.Printf(
			"can't split %d-sized slice into %d equal chunks\n",
			SIZE, CHUNKS)
		return 0
	}
	chunkSize := dataLen / CHUNKS // В техническом задании написано, что надо делать именно так

	chunksMaximums := make([]int, CHUNKS)

	var wg sync.WaitGroup
	wg.Add(CHUNKS)
	for i := range CHUNKS {
		start := i * chunkSize
		end := start + chunkSize

		chunk := data[start:end]

		go func(chunk []int, index int) {
			defer wg.Done()
			chunkMax := maximum(chunk)
			// тут слайс chunksMaximums изменяется из нескольких горутин
			// я так и не понял, почему здесь не нужна синхронизация
			// предположу, что изменять элементы с разными индексами в слайсе одновременно это потокобезопасно
			chunksMaximums[index] = chunkMax
		}(chunk, i)
	}
	wg.Wait()

	return maximum(chunksMaximums)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	randInts := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(randInts)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	maxChunks(randInts)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
