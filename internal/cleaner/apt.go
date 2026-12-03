package cleaner

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const defaultAptCacheDir = "/var/cache/apt/archives"

// AptCacheCleaner removes cached .deb packages using apt-get autoclean or clean.
type AptCacheCleaner struct {
	Mode     string
	CacheDir string
}

// NewAptCacheCleaner creates an AptCacheCleaner with the given mode ("autoclean" or "clean").
// An empty mode defaults to "autoclean".
func NewAptCacheCleaner(mode string) *AptCacheCleaner {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "" {
		mode = "autoclean"
	}
	return &AptCacheCleaner{
		Mode:     mode,
		CacheDir: defaultAptCacheDir,
	}
}

func (a *AptCacheCleaner) Name() string {
	return "APT Cache"
}

func (a *AptCacheCleaner) Analyze() (*Result, error) {
	switch a.Mode {
	case "autoclean":
		out, err := RunCommand("apt-get", "-s", "autoclean")
		if err != nil && !isPartialDirPermissionError(out) {
			return nil, fmt.Errorf("apt-get autoclean dry-run: %w: %s", err, out)
		}
		return parseAptAutocleanOutput(a.Name(), out), nil
	case "clean":
		return a.analyzeCacheDir()
	default:
		return nil, fmt.Errorf("unsupported apt_clean_mode %q (expected \"autoclean\" or \"clean\")", a.Mode)
	}
}

func (a *AptCacheCleaner) Clean() (*Result, error) {
	analyzeResult, err := a.Analyze()
	if err != nil {
		return nil, err
	}
	if analyzeResult.ItemsFound == 0 {
		return analyzeResult, nil
	}

	out, err := RunCommand("sudo", "apt-get", a.Mode)
	if err != nil {
		if isPermissionError(out) {
			return &Result{
				Name:       a.Name(),
				Skipped:    true,
				SkipReason: "requires root (run with sudo)",
			}, nil
		}
		return nil, fmt.Errorf("apt-get %s: %w: %s", a.Mode, err, out)
	}

	return analyzeResult, nil
}

func (a *AptCacheCleaner) analyzeCacheDir() (*Result, error) {
	r := &Result{Name: a.Name()}

	entries, err := os.ReadDir(a.CacheDir)
	if err != nil {
		if os.IsNotExist(err) {
			return r, nil
		}
		return nil, fmt.Errorf("reading apt cache %s: %w", a.CacheDir, err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".deb") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		r.ItemsFound++
		r.SpaceSaved += info.Size()
		r.Details = append(r.Details, filepath.Join(a.CacheDir, entry.Name()))
	}

	return r, nil
}

var aptDelRe = regexp.MustCompile(
	`^Del\s+(\S+)\s+(\S+)\s+\[([\d.,]+)\s*(GB|GiB|MB|MiB|kB|KB|KiB|B)\]`,
)

func parseAptAutocleanOutput(name, output string) *Result {
	r := &Result{Name: name}
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		matches := aptDelRe.FindStringSubmatch(line)
		if matches == nil {
			continue
		}
		r.ItemsFound++
		r.SpaceSaved += parseAptSize(matches[3], matches[4])
		r.Details = append(r.Details, fmt.Sprintf("%s %s", matches[1], matches[2]))
	}
	return r
}

func parseAptSize(numStr, unit string) int64 {
	normalized := normalizeAptNumber(numStr)
	size, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return 0
	}

	switch unit {
	case "GiB":
		return int64(size * 1024 * 1024 * 1024)
	case "GB":
		return int64(size * 1000 * 1000 * 1000)
	case "MiB":
		return int64(size * 1024 * 1024)
	case "MB":
		return int64(size * 1000 * 1000)
	case "KiB":
		return int64(size * 1024)
	case "kB", "KB":
		return int64(size * 1000)
	default:
		return int64(size)
	}
}

func normalizeAptNumber(s string) string {
	hasComma := strings.Contains(s, ",")
	hasDot := strings.Contains(s, ".")

	switch {
	case hasComma && hasDot:
		if strings.LastIndex(s, ",") > strings.LastIndex(s, ".") {
			return strings.ReplaceAll(strings.ReplaceAll(s, ".", ""), ",", ".")
		}
		return strings.ReplaceAll(s, ",", "")
	case hasComma:
		parts := strings.Split(s, ",")
		if len(parts) == 2 && len(parts[1]) == 3 {
			return strings.ReplaceAll(s, ",", "")
		}
		return strings.ReplaceAll(s, ",", ".")
	default:
		return s
	}
}

func isPermissionError(out string) bool {
	lower := strings.ToLower(out)
	return strings.Contains(lower, "permission denied") ||
		strings.Contains(lower, "are you root")
}

// isPartialDirPermissionError detects the benign non-root error APT emits at the end
// of `apt-get -s autoclean` when /var/cache/apt/archives/partial/ is mode 0700 (_apt:root).
func isPartialDirPermissionError(out string) bool {
	return strings.Contains(out, "/archives/partial") && isPermissionError(out)
}
