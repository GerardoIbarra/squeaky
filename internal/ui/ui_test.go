package ui

import (
	"strings"
	"testing"
)

func TestConfirm(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "lowercase y", input: "y\n", want: true},
		{name: "uppercase Y", input: "Y\n", want: true},
		{name: "lowercase yes", input: "yes\n", want: true},
		{name: "mixed case YES with spaces", input: "  YeS  \n", want: true},
		{name: "lowercase n", input: "n\n", want: false},
		{name: "no", input: "no\n", want: false},
		{name: "empty enter defaults to no", input: "\n", want: false},
		{name: "eof defaults to no", input: "", want: false},
		{name: "unrelated input defaults to no", input: "maybe\n", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Confirm(strings.NewReader(tt.input), "Proceed?")
			if got != tt.want {
				t.Errorf("Confirm(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
