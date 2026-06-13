package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	// Обычный случай: проверяем длину и что все числа положительные
	size := 1000
	data := generateRandomElements(size)
	if len(data) != size {
		t.Errorf("ожидалась длина %d, получено %d", size, len(data))
	}
	for i, v := range data {
		if v <= 0 {
			t.Errorf("элемент[%d] = %d: ожидалось положительное число", i, v)
		}
	}

	// Крайний случай: размер 0
	emptyData := generateRandomElements(0)
	if len(emptyData) != 0 {
		t.Errorf("ожидался пустой слайс при size=0, получена длина %d", len(emptyData))
	}

	// Крайний случай: отрицательный размер
	negData := generateRandomElements(-5)
	if len(negData) != 0 {
		t.Errorf("ожидался пустой слайс при size=-5, получена длина %d", len(negData))
	}

	// Крайний случай: размер 1
	singleData := generateRandomElements(1)
	if len(singleData) != 1 {
		t.Errorf("ожидалась длина 1, получено %d", len(singleData))
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{
			name:     "обычный слайс",
			input:    []int{3, 1, 4, 1, 5, 9, 2, 6},
			expected: 9,
		},
		{
			name:     "один элемент",
			input:    []int{42},
			expected: 42,
		},
		{
			name:     "пустой слайс",
			input:    []int{},
			expected: 0,
		},
		{
			name:     "все элементы одинаковые",
			input:    []int{7, 7, 7, 7},
			expected: 7,
		},
		{
			name:     "максимум в начале",
			input:    []int{100, 50, 25, 10},
			expected: 100,
		},
		{
			name:     "максимум в конце",
			input:    []int{10, 25, 50, 100},
			expected: 100,
		},
		{
			name:     "два элемента",
			input:    []int{3, 8},
			expected: 8,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := maximum(tc.input)
			if got != tc.expected {
				t.Errorf("maximum(%v) = %d, ожидалось %d", tc.input, got, tc.expected)
			}
		})
	}
}