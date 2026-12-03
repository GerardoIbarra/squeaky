package cmd

import (
	"fmt"
	"testing"

	"github.com/jcstr/squeaky/internal/cleaner"
	"github.com/jcstr/squeaky/internal/config"
)

func TestBuildCleaners(t *testing.T) {
	tests := []struct {
		name      string
		available map[string]bool
		wantNames []string
	}{
		{
			name:      "arch linux",
			available: map[string]bool{"pacman": true},
			wantNames: []string{"Pacman Cache", "Orphaned Packages", "User Cache", "Journal Logs", "Temp Files"},
		},
		{
			name:      "debian",
			available: map[string]bool{"apt-get": true},
			wantNames: []string{"APT Cache", "Orphaned Packages", "User Cache", "Journal Logs", "Temp Files"},
		},
		{
			name:      "unknown distro falls back to generic cleaners",
			available: map[string]bool{},
			wantNames: []string{"User Cache", "Journal Logs", "Temp Files"},
		},
	}

	cfg := config.DefaultConfig()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orig := cleaner.LookPath
			defer func() { cleaner.LookPath = orig }()

			cleaner.LookPath = func(file string) (string, error) {
				if tt.available[file] {
					return "/usr/bin/" + file, nil
				}
				return "", fmt.Errorf("not found")
			}

			got := buildCleaners(cfg)
			if len(got) != len(tt.wantNames) {
				t.Fatalf("len(buildCleaners) = %d, want %d", len(got), len(tt.wantNames))
			}
			for i, c := range got {
				if c.Name() != tt.wantNames[i] {
					t.Errorf("cleaner[%d].Name() = %q, want %q", i, c.Name(), tt.wantNames[i])
				}
			}
		})
	}
}
