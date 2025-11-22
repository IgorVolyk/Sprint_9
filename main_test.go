package main

import (
	"testing"
)

// TestGenerateRandomElements тестирует функцию generateRandomElements
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name           string
		inputSize      int
		expectedLength int
	}{
		{"Positive size", 100, 100},
		{"Zero size", 0, 0},
		{"Large size", 10000, 10000},
		{"Negative size", -10, 0}, // крайний случай
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.inputSize)

			// Проверяем размер возвращаемого слайса
			if len(result) != tt.expectedLength {
				t.Errorf("Для размера %d ожидался слайс длины %d, получен слайс длины %d",
					tt.inputSize, tt.expectedLength, len(result))
			}

			// Для положительного размера проверяем, что слайс не nil
			if tt.inputSize > 0 && result == nil {
				t.Error("Для положительного размера слайс не должен быть nil")
			}
		})
	}
}

// TestMaximum тестирует функцию maximum с ключевыми случаями
func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{"Empty slice", []int{}, 0},
		{"Single element", []int{42}, 42},
		{"Normal case", []int{1, 5, 3, 9, 2}, 9},
		{"Max at beginning", []int{100, 2, 3}, 100},
		{"Max at end", []int{1, 2, 100}, 100},
		{"With duplicates", []int{5, 10, 10, 3}, 10},
		{"All same elements", []int{7, 7, 7}, 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.input)
			if result != tt.expected {
				t.Errorf("maximum(%v) = %d, expected %d", tt.input, result, tt.expected)
			}
		})
	}
}
