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

	max := data[0]
	for _, v := range data {
		if v > max {
			max = v
		}
	}
	return max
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
	for i := range CHUNKS {
		wg.Add(1)
		go func(s []int) {
			maxs[i] = maximum(s)
			wg.Done()
		}(data[i*offset : (i+1)*offset])
	}
	wg.Wait()

	return maximum(maxs)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	elements := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(elements)
	elapsed := time.Duration(time.Since(start))
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d us\n", max, elapsed.Microseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(elements)
	elapsed = time.Duration(time.Since(start))
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d us\n", max, elapsed.Microseconds())
}
