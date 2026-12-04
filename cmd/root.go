package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/jcstr/squeaky/internal/cleaner"
	"github.com/jcstr/squeaky/internal/config"
	"github.com/jcstr/squeaky/internal/ui"
)

var (
	cfgFile  string
	skipList []string
	verbose  bool
)

var rootCmd = &cobra.Command{
	Use:   "squeaky",
	Short: "Keep your Linux system squeaky clean",
	Long: `Squeaky is a Linux system cleanup tool for Arch Linux and Debian-based distros.
It removes package cache cruft, orphaned packages, old logs,
and stale cache files to keep your system lean.

Run 'squeaky dry' to see what can be cleaned.
Run 'squeaky clean' to actually clean (prompts for sudo).`,
}

func buildCleaners(cfg *config.Config) []cleaner.Cleaner {
	var allCleaners []cleaner.Cleaner

	switch cleaner.DetectPackageManager() {
	case cleaner.PackageManagerPacman:
		allCleaners = append(allCleaners,
			cleaner.NewPacmanCleaner(cfg.PacmanKeep),
			cleaner.NewOrphanCleaner(),
		)
	case cleaner.PackageManagerApt:
		allCleaners = append(allCleaners,
			cleaner.NewAptCacheCleaner(cfg.AptCleanMode),
			cleaner.NewAptOrphanCleaner(),
		)
	}

	allCleaners = append(allCleaners,
		cleaner.NewUserCacheCleaner(cfg.CacheMaxDays),
		cleaner.NewJournalCleaner(cfg.JournalMaxAge),
		cleaner.NewTmpCleaner(cfg.TmpMaxDays),
	)

	return allCleaners
}

func runCleaners(allCleaners []cleaner.Cleaner, skipSet map[string]bool, dryRun bool) []*cleaner.Result {
	var results []*cleaner.Result

	for _, c := range allCleaners {
		if skipSet[c.Name()] {
			results = append(results, &cleaner.Result{
				Name:       c.Name(),
				Skipped:    true,
				SkipReason: "skipped by user",
			})
			continue
		}

		ui.Header(c.Name())

		var (
			result *cleaner.Result
			err    error
		)
		if dryRun {
			result, err = c.Analyze()
		} else {
			result, err = c.Clean()
		}

		if err != nil {
			fmt.Fprintf(os.Stderr, "    error: %v\n", err)
			results = append(results, &cleaner.Result{
				Name:  c.Name(),
				Error: err,
			})
			continue
		}

		ui.PrintResult(result)
		if verbose && len(result.Details) > 0 {
			for _, d := range result.Details {
				fmt.Printf("      %s\n", d)
			}
		}

		results = append(results, result)
	}

	return results
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "",
		"config file (default: ~/.config/squeaky/squeaky.yaml)")
}
