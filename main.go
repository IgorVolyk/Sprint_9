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
		return []int{}
	}

	random := rand.New(rand.NewSource(time.Now().UnixNano()))
	elements := make([]int, size)

	for i := 0; i < size; i++ {
		elements[i] = random.Intn(size) // Генерируем числа от 0 до size-1
	}

	return elements
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxValue := data[0]
	for _, value := range data {
		if value > maxValue {
			maxValue = value
		}
	}
	return maxValue
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	chunkSize := len(data) / CHUNKS
	partialMaxs := make([]int, CHUNKS)
	var waitGroup sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		waitGroup.Add(1)

		startIndex := i * chunkSize
		endIndex := startIndex + chunkSize

		// Для последнего чанка берем все оставшиеся элементы
		if i == CHUNKS-1 {
			endIndex = len(data)
		}

		go func(chunkIndex, start, end int) {
			defer waitGroup.Done()

			chunkMax := data[start]
			for j := start; j < end; j++ {
				if data[j] > chunkMax {
					chunkMax = data[j]
				}
			}
			partialMaxs[chunkIndex] = chunkMax
		}(i, startIndex, endIndex)
	}

	waitGroup.Wait()

	// Находим общий максимум среди частичных результатов
	finalMax := partialMaxs[0]
	for _, value := range partialMaxs {
		if value > finalMax {
			finalMax = value
		}
	}

	return finalMax
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	randomData := generateRandomElements(SIZE)

	if len(randomData) == 0 {
		fmt.Println("Ошибка: не удалось сгенерировать данные")
		return
	}

	// Однопоточная версия
	fmt.Println("Ищем максимальное значение в один поток")
	startTime := time.Now()
	maxValue := maximum(randomData)
	elapsedTime := time.Since(startTime).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxValue, elapsedTime)

	// Многопоточная версия
	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	startTime = time.Now()
	maxValue = maxChunks(randomData)
	elapsedTime = time.Since(startTime).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxValue, elapsedTime)
}
