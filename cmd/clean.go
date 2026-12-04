package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/jcstr/squeaky/internal/cleaner"
	"github.com/jcstr/squeaky/internal/config"
	"github.com/jcstr/squeaky/internal/ui"
)

var assumeYes bool

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Actually clean your system",
	Long:  "Preview what will be cleaned, ask for confirmation, and remove stale packages, caches, logs, and temp files. Prompts for sudo if needed.",
	RunE:  runClean,
}

func init() {
	cleanCmd.Flags().StringSliceVar(&skipList, "skip", nil,
		`cleaners to skip (e.g., --skip "Pacman Cache,Journal Logs")`)
	cleanCmd.Flags().BoolVarP(&verbose, "verbose", "v", false,
		"show individual file details")
	cleanCmd.Flags().BoolVarP(&assumeYes, "yes", "y", false,
		"skip confirmation prompt")
	rootCmd.AddCommand(cleanCmd)
}

func runClean(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(cfgFile)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	skipSet := make(map[string]bool)
	for _, s := range cfg.SkipCleaners {
		skipSet[s] = true
	}
	for _, s := range skipList {
		skipSet[s] = true
	}

	allCleaners := buildCleaners(cfg)

	if !assumeYes {
		ui.Banner()
		preview := runCleaners(allCleaners, skipSet, true)
		ui.Summary(preview, true)

		if !hasCleanableItems(preview) {
			return nil
		}

		if !ui.Confirm(os.Stdin, "Proceed with cleanup?") {
			ui.Cancelled()
			return nil
		}
		fmt.Println()
	}

	// If not root, re-exec with sudo (prompts for password).
	// Pass --yes so the elevated process does not prompt a second time.
	if os.Geteuid() != 0 {
		binary, err := exec.LookPath("sudo")
		if err != nil {
			return fmt.Errorf("sudo not found: %w", err)
		}
		if err := syscall.Exec(binary, buildSudoArgs(os.Args, assumeYes), os.Environ()); err != nil {
			return fmt.Errorf("exec sudo: %w", err)
		}
	}

	if assumeYes {
		ui.Banner()
	}

	results := runCleaners(allCleaners, skipSet, false)

	ui.Summary(results, false)
	return nil
}

func hasCleanableItems(results []*cleaner.Result) bool {
	for _, r := range results {
		if !r.Skipped && r.Error == nil && r.ItemsFound > 0 {
			return true
		}
	}
	return false
}

func buildSudoArgs(origArgs []string, alreadyYes bool) []string {
	sysArgs := make([]string, 0, len(origArgs)+2)
	sysArgs = append(sysArgs, "sudo")
	sysArgs = append(sysArgs, origArgs...)
	if !alreadyYes {
		sysArgs = append(sysArgs, "--yes")
	}
	return sysArgs
}
