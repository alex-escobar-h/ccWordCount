package main

import (
	"testing"
)

type Test struct {
	name     string
	input    []byte
	expected int
}

func TestGetLineCount(t *testing.T) {
	tests := []Test{
		{
			name:     "Empty file",
			input:    []byte{},
			expected: 0,
		},
		{
			name:     "26 lines with trailing newline",
			input:    []byte("a\nb\nc\nd\ne\nf\ng\nh\ni\nj\nk\nl\nm\nn\no\np\nq\nr\ns\nt\nu\nv\nw\nx\ny\nz\n"),
			expected: 26,
		},

		{
			name:     "newline only (8)",
			input:    []byte("\n\n\n\n\n\n\n\n"),
			expected: 8,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetLineCount(tt.input)
			if result != tt.expected {
				t.Errorf("GetLineCount() = %d, expected %d", result, tt.expected)
			}
		})
	}
}

func TestGetByteCount(t *testing.T) {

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

				t.Errorf("GetByteCount() = %d, expected %d", result, tt.expected)
			}
		})
	}

}
