package main

import (
	"testing"
)

func TestRemoveDuplicates(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
		want     []int
	}{
		{
			name:     "Example 1: [1,1,2]",
			input:    []int{1, 1, 2},
			expected: 2,
			want:     []int{1, 2},
		},
		{
			name:     "Example 2: [0,0,1,1,1,2,2,3,3,4]",
			input:    []int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4},
			expected: 5,
			want:     []int{0, 1, 2, 3, 4},
		},
		{
			name:     "No duplicates: [1,2,3,4,5]",
			input:    []int{1, 2, 3, 4, 5},
			expected: 5,
			want:     []int{1, 2, 3, 4, 5},
		},
		{
			name:     "All duplicates: [1,1,1,1]",
			input:    []int{1, 1, 1, 1},
			expected: 1,
			want:     []int{1},
		},
		{
			name:     "Empty array: []",
			input:    []int{},
			expected: 0,
			want:     []int{},
		},
		{
			name:     "Single element: [1]",
			input:    []int{1},
			expected: 1,
			want:     []int{1},
		},
		{
			name:     "Two different elements: [1,2]",
			input:    []int{1, 2},
			expected: 2,
			want:     []int{1, 2},
		},
		{
			name:     "Two duplicate elements: [5,5]",
			input:    []int{5, 5},
			expected: 1,
			want:     []int{5},
		},
		{
			name:     "Negative numbers: [-1,-1,0,0,1,1,2]",
			input:    []int{-1, -1, 0, 0, 1, 1, 2},
			expected: 4,
			want:     []int{-1, 0, 1, 2},
		},
		{
			name:     "Large duplicates: [1,1,1,2,2,2,3,3,3]",
			input:    []int{1, 1, 1, 2, 2, 2, 3, 3, 3},
			expected: 3,
			want:     []int{1, 2, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a copy of input for comparison
			inputCopy := make([]int, len(tt.input))
			copy(inputCopy, tt.input)

			// Call the function
			k := RemoveDuplicates(tt.input)

			// Check the return value (count of unique elements)
			if k != tt.expected {
				t.Errorf("RemoveDuplicates(%v) returned %d, expected %d", inputCopy, k, tt.expected)
			}

			// Check the first k elements of the modified array
			for i := 0; i < k; i++ {
				if tt.input[i] != tt.want[i] {
					t.Errorf("RemoveDuplicates(%v): at index %d, got %d, expected %d", inputCopy, i, tt.input[i], tt.want[i])
				}
			}
		})
	}
}

// BenchmarkRemoveDuplicates benchmarks the RemoveDuplicates function
func BenchmarkRemoveDuplicates(b *testing.B) {
	// Create a large sorted array with duplicates
	arr := make([]int, 10000)
	for i := 0; i < 10000; i++ {
		arr[i] = i / 2 // Creates duplicates
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		RemoveDuplicates(arr)
	}
}
