package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jcstr/squeaky/internal/config"
	"github.com/jcstr/squeaky/internal/ui"
)

var dryCmd = &cobra.Command{
	Use:   "dry",
	Short: "Show what would be cleaned (dry-run)",
	Long:  "Analyze your system and show what would be cleaned without making any changes.",
	RunE:  runDry,
}

func init() {
	dryCmd.Flags().StringSliceVar(&skipList, "skip", nil,
		`cleaners to skip (e.g., --skip "Pacman Cache,Journal Logs")`)
	dryCmd.Flags().BoolVarP(&verbose, "verbose", "v", false,
		"show individual file details")
	rootCmd.AddCommand(dryCmd)
}

func runDry(cmd *cobra.Command, args []string) error {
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

	ui.Banner()
	ui.DryRunBanner()

	results := runCleaners(allCleaners, skipSet, true)

	ui.Summary(results, true)
	ui.DryRunHint()
	return nil
}
