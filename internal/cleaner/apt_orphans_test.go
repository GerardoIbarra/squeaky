package cleaner

import (
	"fmt"
	"testing"
)

func TestParseAptAutoremoveOutput(t *testing.T) {
	tests := []struct {
		name      string
		output    string
		wantItems int
		wantSpace int64
	}{
		{
			name: "with orphans and freed space",
			output: `Reading package lists... Done
Building dependency tree... Done
The following packages will be REMOVED:
  libfoo1 libbar2
0 upgraded, 0 newly installed, 2 to remove and 0 not upgraded.
After this operation, 12.5 MB disk space will be freed.
Remv libfoo1 [1.2.3-1]
Remv libbar2 [4.5.6-2]
`,
			wantItems: 2,
			wantSpace: 12500000,
		},
		{
			name: "no orphans",
			output: `Reading package lists... Done
Building dependency tree... Done
0 upgraded, 0 newly installed, 0 to remove and 0 not upgraded.
`,
			wantItems: 0,
			wantSpace: 0,
		},
		{
			name: "localized output without english summary",
			output: `Leyendo lista de paquetes... Hecho
Se liberarán 5,0 MB de espacio de disco después de esta operación.
Remv libold1 [1.0-1]
`,
			wantItems: 1,
			wantSpace: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := parseAptAutoremoveOutput("Orphaned Packages", tt.output)
			if res.ItemsFound != tt.wantItems {
				t.Errorf("ItemsFound = %d, want %d", res.ItemsFound, tt.wantItems)
			}
			if res.SpaceSaved != tt.wantSpace {
				t.Errorf("SpaceSaved = %d, want %d", res.SpaceSaved, tt.wantSpace)
			}
		})
	}
}

func TestAptOrphanAnalyzeAndClean(t *testing.T) {
	orig := RunCommand
	defer func() { RunCommand = orig }()

	var cleanCalled bool
	RunCommand = func(name string, args ...string) (string, error) {
		if name == "apt-get" {
			return "After this operation, 400 kB disk space will be freed.\nRemv libfoo [1.0]\nRemv libbar [2.0]\n", nil
		}
		if name == "sudo" {
			cleanCalled = true
			return "", nil
		}
		return "", fmt.Errorf("unexpected command: %s", name)
	}

	c := NewAptOrphanCleaner()
	res, err := c.Clean()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cleanCalled {
		t.Error("expected sudo apt-get autoremove -y to be called")
	}
	if res.ItemsFound != 2 {
		t.Errorf("ItemsFound = %d, want 2", res.ItemsFound)
	}
	if res.SpaceSaved != 400000 {
		t.Errorf("SpaceSaved = %d, want 400000", res.SpaceSaved)
	}
}

func TestAptOrphanAnalyzeFallsBackToDpkgQuery(t *testing.T) {
	orig := RunCommand
	defer func() { RunCommand = orig }()

	RunCommand = func(name string, args ...string) (string, error) {
		switch name {
		case "apt-get":
			return "Remv libfoo [1.0]\nRemv libbar [2.0]\n", nil
		case "dpkg-query":
			return "1024\n2048\n", nil
		default:
			return "", fmt.Errorf("unexpected command: %s", name)
		}
	}

	c := NewAptOrphanCleaner()
	res, err := c.Analyze()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ItemsFound != 2 {
		t.Errorf("ItemsFound = %d, want 2", res.ItemsFound)
	}
	wantBytes := int64((1024 + 2048) * 1024)
	if res.SpaceSaved != wantBytes {
		t.Errorf("SpaceSaved = %d, want %d", res.SpaceSaved, wantBytes)
	}
}

func TestParseDpkgSizes(t *testing.T) {
	tests := []struct {
		name   string
		output string
		want   int64
	}{
		{name: "valid sizes", output: "100\n250\n", want: 350 * 1024},
		{name: "ignores blank and invalid lines", output: "\n50\ndpkg-query: error\n-5\n", want: 50 * 1024},
		{name: "empty", output: "", want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseDpkgSizes(tt.output); got != tt.want {
				t.Errorf("parseDpkgSizes() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestAptOrphanCleanNoOrphansSkipsSudo(t *testing.T) {
	orig := RunCommand
	defer func() { RunCommand = orig }()

	RunCommand = func(name string, args ...string) (string, error) {
		if name == "sudo" {
			t.Fatal("sudo should not be called when there are no orphans")
		}
		return "0 upgraded, 0 newly installed, 0 to remove and 0 not upgraded.\n", nil
	}

	c := NewAptOrphanCleaner()
	res, err := c.Clean()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ItemsFound != 0 {
		t.Errorf("ItemsFound = %d, want 0", res.ItemsFound)
	}
}
