package cleaner

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// AptOrphanCleaner removes orphaned packages via apt-get autoremove.
type AptOrphanCleaner struct{}

func NewAptOrphanCleaner() *AptOrphanCleaner {
	return &AptOrphanCleaner{}
}

func (a *AptOrphanCleaner) Name() string {
	return "Orphaned Packages"
}

func (a *AptOrphanCleaner) Analyze() (*Result, error) {
	out, err := RunCommand("apt-get", "-s", "autoremove")
	if err != nil {
		return nil, fmt.Errorf("apt-get autoremove dry-run: %w: %s", err, out)
	}
	res := parseAptAutoremoveOutput(a.Name(), out)
	if res.ItemsFound > 0 && res.SpaceSaved == 0 {
		res.SpaceSaved = estimateInstalledSize(res.Details)
	}
	return res, nil
}

func (a *AptOrphanCleaner) Clean() (*Result, error) {
	analyzeResult, err := a.Analyze()
	if err != nil {
		return nil, err
	}
	if analyzeResult.ItemsFound == 0 {
		return analyzeResult, nil
	}

	out, err := RunCommand("sudo", "apt-get", "autoremove", "-y")
	if err != nil {
		if isPermissionError(out) {
			return &Result{
				Name:       a.Name(),
				Skipped:    true,
				SkipReason: "requires root (run with sudo)",
			}, nil
		}
		return nil, fmt.Errorf("apt-get autoremove: %w: %s", err, out)
	}

	return analyzeResult, nil
}

var (
	aptRemvRe  = regexp.MustCompile(`^Remv\s+(\S+)`)
	aptFreedRe = regexp.MustCompile(`After this operation,\s+([\d.,]+)\s*(GB|GiB|MB|MiB|kB|KB|KiB|B)\s+disk space will be freed`)
)

func parseAptAutoremoveOutput(name, output string) *Result {
	r := &Result{Name: name}

	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if matches := aptRemvRe.FindStringSubmatch(line); matches != nil {
			r.Details = append(r.Details, matches[1])
		}
	}
	r.ItemsFound = len(r.Details)

	if matches := aptFreedRe.FindStringSubmatch(output); matches != nil {
		r.SpaceSaved = parseAptSize(matches[1], matches[2])
	}

	return r
}

// estimateInstalledSize queries dpkg-query for the installed size (in KiB) of the given packages.
// It is best-effort and returns 0 if dpkg-query is unavailable or fails.
func estimateInstalledSize(pkgs []string) int64 {
	if len(pkgs) == 0 {
		return 0
	}
	args := append([]string{"-W", "-f=${Installed-Size}\n"}, pkgs...)
	out, err := RunCommand("dpkg-query", args...)
	if err != nil && strings.TrimSpace(out) == "" {
		return 0
	}
	return parseDpkgSizes(out)
}

func parseDpkgSizes(output string) int64 {
	var totalKiB int64
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		kib, err := strconv.ParseInt(line, 10, 64)
		if err != nil || kib < 0 {
			continue
		}
		totalKiB += kib
	}
	return totalKiB * 1024
}
