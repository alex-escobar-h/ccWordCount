package main

import (
	"testing"
)

func TestGetByteCount(t *testing.T) {
	type Test struct {
		name     string
		input    []byte
		expected int
	}

	tests := []Test{
		{
			name:     "Empty file",
			input:    []byte{},
			expected: 0,
		},
		{
			name:     "26 bytes",
			input:    []byte("abcdefghijklmnopqrstuvwxyz"),
			expected: 26,
		},
		{
			name:     "with newline",
			input:    []byte("hello\nworld"),
			expected: 11,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			result := GetByteCount(tt.input)
			if result != tt.expected {

				t.Errorf("getByteCount() = %d, expected %d", result, tt.expected)
			}
		})
	}

}
