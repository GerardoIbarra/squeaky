package cmd

import (
	"errors"
	"reflect"
	"testing"

	"github.com/jcstr/squeaky/internal/cleaner"
)

func TestHasCleanableItems(t *testing.T) {
	tests := []struct {
		name    string
		results []*cleaner.Result
		want    bool
	}{
		{
			name:    "empty results",
			results: nil,
			want:    false,
		},
		{
			name: "only skipped or zero items",
			results: []*cleaner.Result{
				{Name: "A", ItemsFound: 0},
				{Name: "B", ItemsFound: 5, Skipped: true},
				{Name: "C", ItemsFound: 3, Error: errors.New("boom")},
			},
			want: false,
		},
		{
			name: "has cleanable items",
			results: []*cleaner.Result{
				{Name: "A", ItemsFound: 0},
				{Name: "B", ItemsFound: 2},
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hasCleanableItems(tt.results); got != tt.want {
				t.Errorf("hasCleanableItems() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBuildSudoArgs(t *testing.T) {
	tests := []struct {
		name       string
		origArgs   []string
		alreadyYes bool
		want       []string
	}{
		{
			name:       "appends --yes after interactive confirmation",
			origArgs:   []string{"squeaky", "clean", "--skip", "User Cache"},
			alreadyYes: false,
			want:       []string{"sudo", "squeaky", "clean", "--skip", "User Cache", "--yes"},
		},
		{
			name:       "does not duplicate --yes when already set",
			origArgs:   []string{"squeaky", "clean", "-y"},
			alreadyYes: true,
			want:       []string{"sudo", "squeaky", "clean", "-y"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildSudoArgs(tt.origArgs, tt.alreadyYes)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("buildSudoArgs() = %v, want %v", got, tt.want)
			}
		})
	}
}
