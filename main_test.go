package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name    string
		size    int
		wantLen int
	}{
		{"zero size", 0, 0},
		{"negative size", -10, 0},
		{"positive size", 100, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)

			if len(got) != tt.wantLen {
				t.Fatalf("len(generateRandomElements(%d)) = %d, want %d", tt.size, len(got), tt.wantLen)
			}

			for i, value := range got {
				if value <= 0 {
					t.Fatalf("element[%d] = %d, want positive number", i, value)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  int
	}{
		{"empty", nil, 0},
		{"single element", []int{42}, 42},
		{"multiple elements", []int{3, 1, 9, 2}, 9},
		{"all equal", []int{5, 5, 5}, 5},
		{"negative numbers", []int{-5, -1, -3}, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.input); got != tt.want {
				t.Fatalf("maximum(%v) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		if got := maxChunks(nil); got != 0 {
			t.Fatalf("maxChunks(nil) = %d, want 0", got)
		}
	})

	t.Run("single element", func(t *testing.T) {
		input := []int{42}
		if got := maxChunks(input); got != 42 {
			t.Fatalf("maxChunks(%v) = %d, want 42", input, got)
		}
	})

	t.Run("less than CHUNKS", func(t *testing.T) {
		input := []int{3, 1, 9, 2}
		if got := maxChunks(input); got != 9 {
			t.Fatalf("maxChunks(%v) = %d, want 9", input, got)
		}
	})

	t.Run("negative numbers", func(t *testing.T) {
		input := []int{-5, -1, -3}
		if got := maxChunks(input); got != -1 {
			t.Fatalf("maxChunks(%v) = %d, want -1", input, got)
		}
	})

	t.Run("large slice", func(t *testing.T) {
		input := make([]int, 1000)
		for i := range input {
			input[i] = i + 1
		}

		if got := maxChunks(input); got != 1000 {
			t.Fatalf("maxChunks(large slice) = %d, want 1000", got)
		}
	})

	t.Run("size is not divisible by CHUNKS", func(t *testing.T) {
		input := make([]int, CHUNKS*10+3)
		for i := range input {
			input[i] = i + 1
		}

		want := len(input)
		if got := maxChunks(input); got != want {
			t.Fatalf("maxChunks(non-divisible slice) = %d, want %d", got, want)
		}
	})
}