package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{
			name: "positive",
			size: 100,
			want: 100,
		},
		{
			name: "one",
			size: 1,
			want: 1,
		},
		{
			name: "zero",
			size: 0,
			want: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			assert.Equal(t, tt.want, len(got), "generateRandomElements %d len = %d, want %d", tt.size, len(got), tt.want)
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "positive",
			data: []int{1, 2, 3, 4, 5},
			want: 5,
		},
		{
			name: "one",
			data: []int{1},
			want: 1,
		},
		{
			name: "duplicates",
			data: []int{1, 1, 1, 1, 1},
			want: 1,
		},
		{
			name: "zero",
			data: []int{},
			want: 0,
		},
		{
			name: "large",
			data: []int{44, 23, 3, 2, 0},
			want: 44,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			assert.Equal(t, tt.want, got, "maximum %v = %d, want %d", tt.data, got, tt.want)
		})
	}
}

func TestMaxChunks(t *testing.T) {
	test := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "empty",
			data: []int{},
			want: 0,
		},
		{
			name: "single",
			data: []int{1},
			want: 1,
		},
		{
			name: "small",
			data: []int{1, 2, 3, 4, 5},
			want: 5,
		},
		{
			name: "large",
			data: []int{44, 23, 3, 2, 0},
			want: 44,
		},
		{
			name: "review",
			data: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 42},
			want: 42,
		},
	}
	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)
			assert.Equal(t, tt.want, got, "maxChunks %v = %d, want %d", tt.data, got, tt.want)
		})
	}
}
