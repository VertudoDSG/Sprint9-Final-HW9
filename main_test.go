package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Тест для функции generateRandomElements
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		validate func(t *testing.T, result []int)
	}{
		{
			name: "size equals zero",
			size: 0,
			validate: func(t *testing.T, result []int) {
				assert.Empty(t, result, "Ожидался пустой слайс")
			},
		},
		{
			name: "correct size",
			size: 10,
			validate: func(t *testing.T, result []int) {
				assert.Equal(t, 10, len(result), "Ожидалась длина слайса 10")
			},
		},
		{
			name: "slice is not nil for positive size",
			size: 5,
			validate: func(t *testing.T, result []int) {
				assert.NotNil(t, result, "Ожидался не-nil слайс")
			},
		},
		{
			name: "elements are filled",
			size: 100,
			validate: func(t *testing.T, result []int) {
				// Примечание: теоретически все элементы могут быть нулями случайно,
				// но вероятность этого крайне мала, поэтому проверяем, что хотя бы один элемент не равен нулю
				allZeros := true
				for i := 0; i < len(result); i++ {
					if result[i] != 0 {
						allZeros = false
						break
					}
				}
				assert.False(t, allZeros, "Все элементы равны нулю, что крайне маловероятно при случайной генерации")
			},
		},
		{
			name: "large size",
			size: 1000,
			validate: func(t *testing.T, result []int) {
				assert.Equal(t, 1000, len(result), "Ожидалась длина слайса 1000")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)
			tt.validate(t, result)
		})
	}
}

// Тест для функции maximum
func TestMaximum(t *testing.T) {
	// Тест 1: Крайний случай - пустой слайс
	t.Run("empty slice", func(t *testing.T) {
		result := maximum([]int{})
		assert.Equal(t, 0, result, "Ожидалось 0 для пустого слайса")
	})

	// Тест 2: Крайний случай - nil слайс
	t.Run("nil slice", func(t *testing.T) {
		result := maximum(nil)
		assert.Equal(t, 0, result, "Ожидалось 0 для nil слайса")
	})

	// Тест 3: Крайний случай - слайс с одним элементом
	t.Run("single element", func(t *testing.T) {
		data := []int{42}
		result := maximum(data)
		assert.Equal(t, 42, result)
	})

	// Тест 4: Обычный случай - слайс с несколькими элементами
	t.Run("multiple elements", func(t *testing.T) {
		data := []int{1, 5, 3, 9, 2, 7}
		result := maximum(data)
		assert.Equal(t, 9, result)
	})

	// Тест 5: Максимум в начале слайса
	t.Run("maximum at start", func(t *testing.T) {
		data := []int{100, 5, 3, 9, 2, 7}
		result := maximum(data)
		assert.Equal(t, 100, result)
	})

	// Тест 6: Максимум в конце слайса
	t.Run("maximum at end", func(t *testing.T) {
		data := []int{1, 5, 3, 9, 2, 100}
		result := maximum(data)
		assert.Equal(t, 100, result)
	})

	// Тест 7: Слайс с отрицательными числами
	t.Run("negative numbers", func(t *testing.T) {
		data := []int{-10, -5, -20, -1, -15}
		result := maximum(data)
		assert.Equal(t, -1, result)
	})

	// Тест 8: Слайс с смешанными положительными и отрицательными числами
	t.Run("mixed positive and negative", func(t *testing.T) {
		data := []int{-10, 5, -20, 15, -1}
		result := maximum(data)
		assert.Equal(t, 15, result)
	})

	// Тест 9: Слайс с одинаковыми элементами
	t.Run("all elements equal", func(t *testing.T) {
		data := []int{5, 5, 5, 5, 5}
		result := maximum(data)
		assert.Equal(t, 5, result)
	})

	// Тест 10: Слайс с нулями
	t.Run("zeros", func(t *testing.T) {
		data := []int{0, 0, 0}
		result := maximum(data)
		assert.Equal(t, 0, result)
	})

	// Тест 11: Большой слайс
	t.Run("large slice", func(t *testing.T) {
		data := make([]int, 1000)
		for i := 0; i < 1000; i++ {
			data[i] = i
		}
		result := maximum(data)
		assert.Equal(t, 999, result)
	})
}
