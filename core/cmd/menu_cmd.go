package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/Etherveo/kopi/internal/config"
	"github.com/Etherveo/kopi/internal/crud"
	"github.com/Etherveo/kopi/internal/exec"
	"github.com/Etherveo/kopi/internal/menu"
)

var menuCmd = &cobra.Command{
	Use:   "menu",
	Short: "Launch the interactive command menu",
	Long: `Opens an interactive nested-folder menu showing all commands in the commands/
directory. Navigate with numbered selections, "00" to browse subfolders,
"0" to go back, and "esc" to return to root.

This is the same UX from the legacy laravel-js prototype, now implemented
once in Core.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return launchMenu()
	},
}

func launchMenu() error {
	projectRoot, err := crud.FindProjectRoot(".")
	if err != nil {
		return err
	}

	cfg, err := config.Load(projectRoot)
	if err != nil {
		return fmt.Errorf("cannot load config: %w", err)
	}

	commandsDir := filepath.Join(projectRoot, cfg.Core.CommandsDir)

	return menu.Run(menu.Options{
		CommandsDir: commandsDir,
		ProjectRoot: projectRoot,
		Runner: func(entry menu.CommandEntry) error {
			fmt.Printf("\n▶ Running: %s\n\n", entry.Name)
			return exec.RunScript(entry.FilePath, nil)
		},
	})
}

func init() {
	rootCmd.AddCommand(menuCmd)
}
