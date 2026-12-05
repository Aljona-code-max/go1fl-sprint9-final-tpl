package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE           = 10_000_000
	CHUNKS         = 8
	maxRandomValue = 1_000_000
)

// generateRandomElements создаёт слайс положительных случайных чисел.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	elements := make([]int, size)
	for i := range elements {
		elements[i] = rand.Intn(maxRandomValue) + 1
	}

	return elements
}

// maximum возвращает максимальное значение в слайсе.
// Для пустого слайса возвращает 0, чтобы не паниковать.
func maximum(elements []int) int {
	if len(elements) == 0 {
		return 0
	}

	maxValue := elements[0]
	for _, value := range elements[1:] {
		if value > maxValue {
			maxValue = value
		}
	}

	return maxValue
}

// maxChunks ищет максимум, разбивая слайс на CHUNKS частей
// и обрабатывая каждую часть в отдельной горутине.
func maxChunks(elements []int) int {
	n := len(elements)
	if n == 0 {
		return 0
	}

	chunkSize := n / CHUNKS
	remainder := n % CHUNKS

	activeChunks := CHUNKS
	if n < CHUNKS {
		activeChunks = n
	}

	maxima := make([]int, activeChunks)
	var wg sync.WaitGroup

	for i := 0; i < activeChunks; i++ {
		start := i * chunkSize
		if i < remainder {
			start += i
		} else {
			start += remainder
		}

		end := start + chunkSize
		if i < remainder {
			end++
		}

		wg.Add(1)
		go func(index, start, end int) {
			defer wg.Done()
			maxima[index] = maximum(elements[start:end])
		}(i, start, end)
	}

	wg.Wait()

	return maximum(maxima)
}

func main() {
	data := generateRandomElements(SIZE)

	start := time.Now()
	singleMax := maximum(data)
	singleDuration := time.Since(start).Microseconds()

	start = time.Now()
	parallelMax := maxChunks(data)
	parallelDuration := time.Since(start).Microseconds()

	fmt.Printf("Размер массива: %d\n", len(data))
	fmt.Printf("Максимум в одном потоке: %d, время: %d мкс\n", singleMax, singleDuration)
	fmt.Printf("Максимум в %d горутинах: %d, время: %d мкс\n", CHUNKS, parallelMax, parallelDuration)

	if singleMax != parallelMax {
		fmt.Println("Ошибка: значения максимумов не совпадают")
	} else {
		fmt.Println("Результаты совпадают")
	}
}