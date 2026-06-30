// Package cmd defines all cobra CLI commands for vx.
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

const version = "0.1.0-alpha"

var rootCmd = &cobra.Command{
	Use:   "vx",
	Short: "vx — cross-language project orchestrator",
	Long: `vx is a cross-language developer operating layer — part CLI, part project
scaffolder, part process orchestrator.

It provides a unified command surface across language ecosystems (Node, Python,
PHP, etc.) with consistent scaffolding conventions and safety guarantees.`,
	Version: version,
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
