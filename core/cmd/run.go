package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/Etherveo/kopi/internal/config"
	"github.com/Etherveo/kopi/internal/crud"
	"github.com/Etherveo/kopi/internal/exec"
)

var runCmd = &cobra.Command{
	Use:   "run <name-or-path> [args...]",
	Short: "Find and execute a script by name",
	Long: `Finds a script by bare name (searching scripts/ and commands/ directories)
and executes it using a naive extension→runtime mapping.

Phase 0: hardcoded mapping (.js→node, .py→python3). Phase 1+ will use the
full Adapter Contract.

Example: kopi run hello → finds scripts/hello.js → runs "node scripts/hello.js"`,
	Args:               cobra.MinimumNArgs(1),
	DisableFlagParsing: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		scriptArgs := args[1:]

		projectRoot, err := crud.FindProjectRoot(".")
		if err != nil {
			return err
		}

		// Load config to get the scripts/commands directories.
		cfg, err := config.Load(projectRoot)
		if err != nil {
			return fmt.Errorf("cannot load config: %w", err)
		}

		// Build search directories.
		searchDirs := []string{
			filepath.Join(projectRoot, cfg.Core.ScriptsDir),
			filepath.Join(projectRoot, cfg.Core.CommandsDir),
			projectRoot, // Also search project root
		}

		// If the name is already a relative/absolute path, try it directly.
		if filepath.Ext(name) != "" {
			resolved, err := crud.SafeResolve(projectRoot, name)
			if err != nil {
				return err
			}
			return exec.RunScript(resolved, scriptArgs)
		}

		// Search for the script.
		scriptPath, err := exec.FindScript(name, searchDirs)
		if err != nil {
			return err
		}

		return exec.RunScript(scriptPath, scriptArgs)
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
}
