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

// generateRandomElements генерирует слайс случайных целых положительных чисел заданного размера.
// Если передан нулевой или отрицательный размер, возвращает пустой слайс.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}
	data := make([]int, size)
	for i := 0; i < size; i++ {
		data[i] = rand.Intn(size) + 1
	}
	return data
}

// maximum возвращает максимальное значение в слайсе.
// Если слайс пустой, возвращает 0.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	maxVal := data[0]
	for _, v := range data[1:] {
		if v > maxVal {
			maxVal = v
		}
	}
	return maxVal
}

// maxChunks делит слайс на CHUNKS частей, находит максимум в каждой части
// параллельно с помощью горутин и возвращает общий максимум.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	chunkMaxes := make([]int, CHUNKS)
	chunkSize := len(data) / CHUNKS

	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		startIdx := i * chunkSize
		endIdx := startIdx + chunkSize
		if i == CHUNKS-1 {
			endIdx = len(data)
		}
		go func(chunk []int, idx int) {
			defer wg.Done()
			chunkMaxes[idx] = maximum(chunk)
		}(data[startIdx:endIdx], i)
	}

	wg.Wait()
	return maximum(chunkMaxes)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	maxVal := maximum(data)
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", maxVal, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	maxVal = maxChunks(data)
	elapsed = time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", maxVal, elapsed)
}