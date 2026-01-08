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
	// Обработка крайнего случая: если размер равен 0, возвращаем пустой слайс
	if size == 0 {
		return nil
	}

	// Создаём слайс заданного размера
	data := make([]int, size)

	// Заполняем слайс случайными числами
	for i := 0; i < size; i++ {
		data[i] = rand.Int()
	}

	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// Обработка крайнего случая: пустой слайс или nil
	if len(data) == 0 {
		return 0
	}

	// Инициализируем максимум первым элементом
	maxValue := data[0]

	// Проходим по остальным элементам и находим максимальный
	for i := 1; i < len(data); i++ {
		if data[i] > maxValue {
			maxValue = data[i]
		}
	}

	return maxValue
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// Обработка крайнего случая: пустой слайс или nil
	if len(data) == 0 {
		return 0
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

		// Создаём слайс-чанк для текущей части
		chunk := data[startIndex:endIndex]

		// Запускаем анонимную функцию в отдельной горутине
		go func(idx int, chunk []int) {
			defer wg.Done() // Уменьшаем счётчик WaitGroup при завершении

			// Находим максимум в текущей части слайса используя функцию maximum
			results[idx] = maximum(chunk)
		}(i, chunk)
	}

	// Ждём завершения всех горутин
	wg.Wait()

	// Находим максимум среди всех частных максимумов используя функцию maximum
	return maximum(results)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)

	// Генерируем слайс с целыми числами
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")

	// Измеряем время выполнения функции maximum
	startTime := time.Now()
	maxValue := maximum(data)
	elapsedTime := time.Since(startTime)
	elapsedMilliseconds := elapsedTime.Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", maxValue, elapsedMilliseconds)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)

	// Измеряем время выполнения функции maxChunks
	startTime = time.Now()
	maxValueChunks := maxChunks(data)
	elapsedTime = time.Since(startTime)
	elapsedMilliseconds = elapsedTime.Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", maxValueChunks, elapsedMilliseconds)
}
