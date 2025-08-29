package main

import (
	"fmt"
	"math/rand"
	"slices"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size < 1 {
		return nil
	}

	rnd := rand.NewSource(time.Now().Unix())

	res := make([]int, size)
	for i := range size {
		res[i] = int(rnd.Int63())
	}

	return res
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		panic("malformed or zero-len data")
	}

	return slices.Max(data)
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		panic("malformed or zero-len data")
	}

	if len(data) < CHUNKS {
		return slices.Max(data)
	}

	var wg sync.WaitGroup
	maxs := make([]int, CHUNKS)
	offset := len(data) / CHUNKS
	for i := range CHUNKS - 1 {
		wg.Add(1)
		go func(s []int) {
			defer wg.Done()
			maxs[i] = slices.Max(s)
		}(data[i*offset : (i+1)*offset])
	}

	wg.Add(1)
	go func(s []int) {
		defer wg.Done()
		maxs[CHUNKS-1] = slices.Max(s)
	}(data[(CHUNKS-1)*offset:])
	wg.Wait()

	return slices.Max(maxs)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	elements := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(elements)
	elapsed := time.Duration(time.Since(start))
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Microseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(elements)
	elapsed = time.Duration(time.Since(start))
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Microseconds())
}
