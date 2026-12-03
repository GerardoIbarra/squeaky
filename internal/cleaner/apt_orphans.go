package cleaner

import (
	"fmt"
	"regexp"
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
	return parseAptAutoremoveOutput(a.Name(), out), nil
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
