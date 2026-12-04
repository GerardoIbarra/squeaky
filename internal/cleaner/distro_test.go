package cleaner

import (
	"fmt"
	"testing"
)

func TestDetectPackageManager(t *testing.T) {
	tests := []struct {
		name      string
		available map[string]bool
		want      PackageManager
	}{
		{
			name:      "arch linux with pacman",
			available: map[string]bool{"pacman": true},
			want:      PackageManagerPacman,
		},
		{
			name:      "debian with apt-get",
			available: map[string]bool{"apt-get": true},
			want:      PackageManagerApt,
		},
		{
			name:      "pacman takes precedence if both exist",
			available: map[string]bool{"pacman": true, "apt-get": true},
			want:      PackageManagerPacman,
		},
		{
			name:      "unknown when neither exists",
			available: map[string]bool{},
			want:      PackageManagerUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orig := LookPath
			defer func() { LookPath = orig }()

			LookPath = func(file string) (string, error) {
				if tt.available[file] {
					return "/usr/bin/" + file, nil
				}
				return "", fmt.Errorf("executable file not found in $PATH")
			}

			got := DetectPackageManager()
			if got != tt.want {
				t.Errorf("DetectPackageManager() = %q, want %q", got, tt.want)
			}
		})
	}
}
