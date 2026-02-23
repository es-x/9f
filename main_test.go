package main

import "testing"

func TestGenerateRandomElementsZero(t *testing.T) {
	data := generateRandomElements(0)

	if len(data) != 0 {
		t.Fatalf("expected empty slice, got %d", len(data))
	}
}

func TestGenerateRandomElementsNegative(t *testing.T) {
	data := generateRandomElements(-10)

	if len(data) != 0 {
		t.Fatalf("expected empty slice for negative size")
	}
}

func TestGenerateRandomElementsSize(t *testing.T) {
	size := 1000
	data := generateRandomElements(size)

	if len(data) != size {
		t.Fatalf("expected %d elements, got %d", size, len(data))
	}
}

func TestMaximumEmpty(t *testing.T) {
	if maximum(nil) != 0 {
		t.Fatal("expected 0 for empty slice")
	}
}

func TestMaximumNormal(t *testing.T) {
	data := []int{1, 5, 3, 9, 2}

	result := maximum(data)

	if result != 9 {
		t.Fatalf("expected 9, got %d", result)
	}
}

func TestMaximumWithNegativeNumbers(t *testing.T) {
	data := []int{-10, -3, -50, -1}

	if maximum(data) != -1 {
		t.Fatalf("expected -1")
	}
}
