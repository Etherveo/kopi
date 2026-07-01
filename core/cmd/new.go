package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/Etherveo/kopi/internal/config"
	"github.com/Etherveo/kopi/internal/crud"
)

var newCmd = &cobra.Command{
	Use:   "new <name>",
	Short: "Scaffold a new kopi project",
	Long:  "Creates a new project directory with a default kopi.config.json.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		// Resolve from current working directory.
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("cannot get working directory: %w", err)
		}

		projectDir := filepath.Join(cwd, name)

		// Check if directory already exists.
		if _, err := os.Stat(projectDir); err == nil {
			return fmt.Errorf("directory %q already exists", name)
		}

		// Create the project directory.
		if err := os.MkdirAll(projectDir, 0755); err != nil {
			return fmt.Errorf("cannot create project directory: %w", err)
		}

		// Generate default config.
		cfg := config.DefaultConfig(name)
		if err := config.Save(projectDir, &cfg); err != nil {
			// Clean up on failure.
			os.RemoveAll(projectDir)
			return fmt.Errorf("cannot create config: %w", err)
		}

		// Create default directories.
		defaultDirs := []string{cfg.Core.ScriptsDir, cfg.Core.CommandsDir}
		for _, dir := range defaultDirs {
			if err := crud.CreateDir(projectDir, dir); err != nil {
				// Non-fatal — log and continue.
				fmt.Fprintf(os.Stderr, "Warning: could not create %s directory: %v\n", dir, err)
			}
		}

		fmt.Printf("✓ Created project %q\n", name)
		fmt.Printf("  → %s\n", projectDir)
		fmt.Printf("  → kopi.config.json\n")
		fmt.Printf("  → %s/\n", cfg.Core.ScriptsDir)
		fmt.Printf("  → %s/\n", cfg.Core.CommandsDir)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(newCmd)
}
