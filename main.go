package main

import (
	"fmt"
	"math"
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
	// Обработка крайнего случая: если размер равен 0, возвращаем пустой слайс
	if size == 0 {
		return []int{}
	}

	// Создаём слайс заданного размера
	data := make([]int, size)

	// Заполняем слайс случайными числами
	for i := 0; i < size; i++ {
		data[i] = int(rand.Int63())
	}

	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// Обработка крайнего случая: пустой слайс или nil
	if len(data) == 0 {
		return math.MinInt
	}

	// Инициализируем максимум первым элементом
	max := data[0]

	// Проходим по остальным элементам и находим максимальный
	for i := 1; i < len(data); i++ {
		if data[i] > max {
			max = data[i]
		}
	}

	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// Обработка крайнего случая: пустой слайс или nil
	if len(data) == 0 {
		return math.MinInt
	}

	// Создаём слайс для хранения максимумов каждой части
	results := make([]int, CHUNKS)

	// Создаём WaitGroup для синхронизации горутин
	var wg sync.WaitGroup

	// Вычисляем размер каждой части
	chunkSize := len(data) / CHUNKS

	// Запускаем горутины для обработки каждой части
	for i := 0; i < CHUNKS; i++ {
		wg.Add(1) // Увеличиваем счётчик WaitGroup

		// Вычисляем начальный и конечный индексы для текущей части
		startIndex := i * chunkSize
		endIndex := startIndex + chunkSize

		// Для последней части устанавливаем конечный индекс на конец слайса
		if i == CHUNKS-1 {
			endIndex = len(data)
		}

		// Запускаем анонимную функцию в отдельной горутине
		go func(idx int, start, end int) {
			defer wg.Done() // Уменьшаем счётчик WaitGroup при завершении

			// Обработка пустой части (когда start >= end)
			if start >= end {
				results[idx] = math.MinInt
				return
			}

			// Находим максимум в текущей части слайса
			chunkMax := data[start]
			for j := start + 1; j < end; j++ {
				if data[j] > chunkMax {
					chunkMax = data[j]
				}
			}

			// Записываем максимум текущей части в слайс результатов
			results[idx] = chunkMax
		}(i, startIndex, endIndex)
	}

	// Ждём завершения всех горутин
	wg.Wait()

	// Находим максимум среди всех частных максимумов
	max := results[0]
	for i := 1; i < CHUNKS; i++ {
		if results[i] > max {
			max = results[i]
		}
	}

	return max
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)

	// Генерируем слайс с целыми числами
	data := generateRandomElements(SIZE)

	// Обработка крайнего случая: если слайс пустой
	if len(data) == 0 {
		fmt.Println("Ошибка: сгенерированный слайс пуст")
		return
	}

	fmt.Println("Ищем максимальное значение в один поток")

	// Измеряем время выполнения функции maximum в микросекундах
	startTime := time.Now()
	maxValue := maximum(data)
	elapsedTime := time.Since(startTime)
	elapsedMicroseconds := elapsedTime.Microseconds()
	elapsedMilliseconds := elapsedMicroseconds / 1000

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", maxValue, elapsedMilliseconds)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)

	// Измеряем время выполнения функции maxChunks в микросекундах
	startTime = time.Now()
	maxValueChunks := maxChunks(data)
	elapsedTime = time.Since(startTime)
	elapsedMicroseconds = elapsedTime.Microseconds()
	elapsedMilliseconds = elapsedMicroseconds / 1000

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", maxValueChunks, elapsedMilliseconds)
}
