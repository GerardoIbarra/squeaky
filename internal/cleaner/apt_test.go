package cleaner

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestParseAptAutocleanOutput(t *testing.T) {
	tests := []struct {
		name      string
		output    string
		wantItems int
		wantSpace int64
	}{
		{
			name: "multiple packages with mixed units",
			output: `Reading package lists... Done
Building dependency tree... Done
Del curl 7.88.1-10+deb12u5 [315 kB]
Del libssl3 3.0.11-1~deb12u2 [2,020 kB]
Del linux-image-6.1.0-17-amd64 6.1.69-1 [65.4 MB]
`,
			wantItems: 3,
			wantSpace: 315000 + 2020000 + 65400000,
		},
		{
			name:      "comma decimal locale",
			output:    "Del vim 9.0.1378-2 [1,5 MB]\n",
			wantItems: 1,
			wantSpace: 1500000,
		},
		{
			name:      "nothing to delete",
			output:    "Reading package lists... Done\nBuilding dependency tree... Done\n",
			wantItems: 0,
			wantSpace: 0,
		},
		{
			name:      "empty output",
			output:    "",
			wantItems: 0,
			wantSpace: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := parseAptAutocleanOutput("APT Cache", tt.output)
			if res.ItemsFound != tt.wantItems {
				t.Errorf("ItemsFound = %d, want %d", res.ItemsFound, tt.wantItems)
			}
			if res.SpaceSaved != tt.wantSpace {
				t.Errorf("SpaceSaved = %d, want %d", res.SpaceSaved, tt.wantSpace)
			}
		})
	}
}

func TestAptCacheAnalyzeAutoclean(t *testing.T) {
	orig := RunCommand
	defer func() { RunCommand = orig }()

	var gotName string
	var gotArgs []string
	RunCommand = func(name string, args ...string) (string, error) {
		gotName = name
		gotArgs = args
		return "Del curl 7.88.1 [315 kB]\n", nil
	}

	ac := NewAptCacheCleaner("")
	res, err := ac.Analyze()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotName != "apt-get" || len(gotArgs) != 2 || gotArgs[0] != "-s" || gotArgs[1] != "autoclean" {
		t.Errorf("unexpected command: %s %v", gotName, gotArgs)
	}
	if res.ItemsFound != 1 {
		t.Errorf("ItemsFound = %d, want 1", res.ItemsFound)
	}
	if res.SpaceSaved != 315000 {
		t.Errorf("SpaceSaved = %d, want 315000", res.SpaceSaved)
	}
}

func TestAptCacheAnalyzeCleanMode(t *testing.T) {
	dir := t.TempDir()

	if err := os.WriteFile(filepath.Join(dir, "pkg1.deb"), make([]byte, 1024), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pkg2.deb"), make([]byte, 2048), 0644); err != nil {
		t.Fatal(err)
	}
	// Non-.deb file and subdirectory should be ignored.
	if err := os.WriteFile(filepath.Join(dir, "lock"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "partial"), 0755); err != nil {
		t.Fatal(err)
	}

	ac := NewAptCacheCleaner("clean")
	ac.CacheDir = dir

	res, err := ac.Analyze()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ItemsFound != 2 {
		t.Errorf("ItemsFound = %d, want 2", res.ItemsFound)
	}
	if res.SpaceSaved != 3072 {
		t.Errorf("SpaceSaved = %d, want 3072", res.SpaceSaved)
	}
}

func TestAptCacheCleanPermissionDenied(t *testing.T) {
	orig := RunCommand
	defer func() { RunCommand = orig }()

	calls := 0
	RunCommand = func(name string, args ...string) (string, error) {
		calls++
		if calls == 1 {
			return "Del curl 7.88.1 [315 kB]\n", nil
		}
		return "E: Could not open lock file - open (13: Permission denied)", fmt.Errorf("exit status 100")
	}

	ac := NewAptCacheCleaner("autoclean")
	res, err := ac.Clean()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Skipped {
		t.Error("expected Skipped = true on permission denied")
	}
}

func TestAptCacheAnalyzeAutocleanPartialPermissionIgnored(t *testing.T) {
	orig := RunCommand
	defer func() { RunCommand = orig }()

	RunCommand = func(name string, args ...string) (string, error) {
		return "Del curl 7.88.1 [315 kB]\nE: Unable to read /var/cache/apt/archives/partial/ - open (13: Permission denied)\n",
			fmt.Errorf("exit status 100")
	}

	ac := NewAptCacheCleaner("autoclean")
	res, err := ac.Analyze()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ItemsFound != 1 {
		t.Errorf("ItemsFound = %d, want 1", res.ItemsFound)
	}
	if res.SpaceSaved != 315000 {
		t.Errorf("SpaceSaved = %d, want 315000", res.SpaceSaved)
	}
}

func TestAptCacheInvalidMode(t *testing.T) {
	ac := NewAptCacheCleaner("bogus")
	if _, err := ac.Analyze(); err == nil {
		t.Error("expected error for unsupported apt_clean_mode")
	}
}
