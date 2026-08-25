package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	test := []struct {
		name string
		size int
		want int
	}{
		{name: "positive", size: 100_000_000, want: 100_000_000},
		{name: "one", size: 1, want: 1},
		{name: "zero", size: 0, want: 0},
	}
	for _, tc := range test {
		t.Run(tc.name, func(t *testing.T) {
			got := generateRandomElements(tc.size)
			if len(got) != tc.want {
				t.Errorf("got %d, want %d", len(got), tc.want)
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	test := []struct {
		name string
		data []int
		want int
	}{
		{name: "positive", data: []int{1, 2, 3, 4, 5}, want: 5},
		{name: "one", data: []int{1}, want: 1},
		{name: "zero", data: []int{}, want: 0},
	}
	for _, tc := range test {
		t.Run(tc.name, func(t *testing.T) {
			got := maximum(tc.data)
			if got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}
