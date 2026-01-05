package main

import (
	"math"
	"testing"
)

// Тест для функции generateRandomElements
func TestGenerateRandomElements(t *testing.T) {
	// Тест 1: Крайний случай - размер равен 0
	t.Run("size equals zero", func(t *testing.T) {
		result := generateRandomElements(0)
		if result == nil {
			t.Error("Ожидался пустой слайс, получен nil")
		}
		if len(result) != 0 {
			t.Errorf("Ожидалась длина слайса 0, получена %d", len(result))
		}
	})

	// Тест 2: Обычный случай - проверка размера слайса
	t.Run("correct size", func(t *testing.T) {
		size := 10
		result := generateRandomElements(size)
		if len(result) != size {
			t.Errorf("Ожидалась длина слайса %d, получена %d", size, len(result))
		}
	})

	// Тест 3: Проверка, что слайс не nil для положительного размера
	t.Run("slice is not nil for positive size", func(t *testing.T) {
		result := generateRandomElements(5)
		if result == nil {
			t.Error("Ожидался не-nil слайс, получен nil")
		}
	})

	// Тест 4: Проверка, что элементы заполнены (не все нули)
	// Примечание: теоретически все элементы могут быть нулями случайно,
	// но вероятность этого крайне мала, поэтому проверяем, что хотя бы один элемент не равен нулю
	t.Run("elements are filled", func(t *testing.T) {
		size := 100
		result := generateRandomElements(size)
		allZeros := true
		for i := 0; i < size; i++ {
			if result[i] != 0 {
				allZeros = false
				break
			}
		}
		if allZeros {
			t.Error("Все элементы равны нулю, что крайне маловероятно при случайной генерации")
		}
	})

	// Тест 5: Проверка большого размера
	t.Run("large size", func(t *testing.T) {
		size := 1000
		result := generateRandomElements(size)
		if len(result) != size {
			t.Errorf("Ожидалась длина слайса %d, получена %d", size, len(result))
		}
	})
}

// Тест для функции maximum
func TestMaximum(t *testing.T) {
	// Тест 1: Крайний случай - пустой слайс
	t.Run("empty slice", func(t *testing.T) {
		result := maximum([]int{})
		if result != math.MinInt {
			t.Errorf("Ожидалось math.MinInt для пустого слайса, получено %d", result)
		}
	})

	// Тест 2: Крайний случай - nil слайс
	t.Run("nil slice", func(t *testing.T) {
		result := maximum(nil)
		if result != math.MinInt {
			t.Errorf("Ожидалось math.MinInt для nil слайса, получено %d", result)
		}
	})

	// Тест 3: Крайний случай - слайс с одним элементом
	t.Run("single element", func(t *testing.T) {
		data := []int{42}
		result := maximum(data)
		expected := 42
		if result != expected {
			t.Errorf("Ожидалось %d, получено %d", expected, result)
		}
	})

	// Тест 4: Обычный случай - слайс с несколькими элементами
	t.Run("multiple elements", func(t *testing.T) {
		data := []int{1, 5, 3, 9, 2, 7}
		result := maximum(data)
		expected := 9
		if result != expected {
			t.Errorf("Ожидалось %d, получено %d", expected, result)
		}
	})

	// Тест 5: Максимум в начале слайса
	t.Run("maximum at start", func(t *testing.T) {
		data := []int{100, 5, 3, 9, 2, 7}
		result := maximum(data)
		expected := 100
		if result != expected {
			t.Errorf("Ожидалось %d, получено %d", expected, result)
		}
	})

	// Тест 6: Максимум в конце слайса
	t.Run("maximum at end", func(t *testing.T) {
		data := []int{1, 5, 3, 9, 2, 100}
		result := maximum(data)
		expected := 100
		if result != expected {
			t.Errorf("Ожидалось %d, получено %d", expected, result)
		}
	})

	// Тест 7: Слайс с отрицательными числами
	t.Run("negative numbers", func(t *testing.T) {
		data := []int{-10, -5, -20, -1, -15}
		result := maximum(data)
		expected := -1
		if result != expected {
			t.Errorf("Ожидалось %d, получено %d", expected, result)
		}
	})

	// Тест 8: Слайс с смешанными положительными и отрицательными числами
	t.Run("mixed positive and negative", func(t *testing.T) {
		data := []int{-10, 5, -20, 15, -1}
		result := maximum(data)
		expected := 15
		if result != expected {
			t.Errorf("Ожидалось %d, получено %d", expected, result)
		}
	})

	// Тест 9: Слайс с одинаковыми элементами
	t.Run("all elements equal", func(t *testing.T) {
		data := []int{5, 5, 5, 5, 5}
		result := maximum(data)
		expected := 5
		if result != expected {
			t.Errorf("Ожидалось %d, получено %d", expected, result)
		}
	})

	// Тест 10: Слайс с нулями
	t.Run("zeros", func(t *testing.T) {
		data := []int{0, 0, 0}
		result := maximum(data)
		expected := 0
		if result != expected {
			t.Errorf("Ожидалось %d, получено %d", expected, result)
		}
	})

	// Тест 11: Большой слайс
	t.Run("large slice", func(t *testing.T) {
		data := make([]int, 1000)
		for i := 0; i < 1000; i++ {
			data[i] = i
		}
		result := maximum(data)
		expected := 999
		if result != expected {
			t.Errorf("Ожидалось %d, получено %d", expected, result)
		}
	})
}
