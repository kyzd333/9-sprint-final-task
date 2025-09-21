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

var mu sync.Mutex

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	// ваш код здесь
	if size == 0 {
		fmt.Println("size can't be zero")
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
		return -1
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
	// ваш код здесь
	dataLen := len(data)
	switch dataLen {
	case 0:
		fmt.Println("can't find maximum in empty slice")
		return -1
	case 1:
		return data[0]
	}

	chunkSize := dataLen / CHUNKS
	// if chunkSize < 2 && (dataLen%CHUNKS) != 0 {
	// 	fmt.Println("incorrect number of CHUNKS")
	// 	return -1
	// }

	chunksMaximums := make([]int, CHUNKS)
	var wg sync.WaitGroup
	wg.Add(CHUNKS)
	for i := 0; i < dataLen; i += chunkSize {
		go func() {
			defer wg.Done()
			chunkMax := maximum(data[i : i+chunkSize])
			mu.Lock() // ??? Алиса сказала что нужно синхронизировать, хотелось бы сделеать с помощьюю каналов
			chunksMaximums = append(chunksMaximums, chunkMax)
			mu.Unlock()
		}()
	}
	wg.Wait()

	return maximum(chunksMaximums)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	// ваш код здесь
	randInts := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	start := time.Now()
	max := maximum(randInts)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	// ваш код здесь
	start = time.Now()
	maxChunks(randInts)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
