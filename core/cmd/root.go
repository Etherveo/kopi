// Package cmd defines all cobra CLI commands for kopi.
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

const version = "0.1.0-alpha"

var rootCmd = &cobra.Command{
	Use:   "kopi",
	Short: "kopi — cross-language project orchestrator",
	Long: `kopi is a cross-language developer operating layer — part CLI, part project
scaffolder, part process orchestrator.

It provides a unified command surface across language ecosystems (Node, Python,
PHP, etc.) with consistent scaffolding conventions and safety guarantees.`,
	Version: version,
	// When invoked with no subcommand, launch the interactive menu.
	// This matches the legacy laravel-js behavior (node app.js → menu).
	RunE: func(cmd *cobra.Command, args []string) error {
		return launchMenu()
	},
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
}
