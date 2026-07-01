package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/Etherveo/kopi/internal/crud"
)

var makeCmdLang string

var makeCmdCmd = &cobra.Command{
	Use:   "make:cmd <path>",
	Short: "Scaffold a reusable script command",
	Long: `Creates a new script file with a real, runnable stub. The language defaults to
JavaScript but can be set with --lang.

Phase 0: naive stub — the file is a standalone script, not yet tied to the
adapter system (that comes in Phase 1+).`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmdPath := args[0]

		projectRoot, err := crud.FindProjectRoot(".")
		if err != nil {
			return err
		}

		tmpl, ok := crud.GetScriptTemplate(makeCmdLang)
		if !ok {
			return fmt.Errorf("unsupported language %q (supported: js, py)", makeCmdLang)
		}

		// Ensure the file has the correct extension.
		if filepath.Ext(cmdPath) == "" {
			cmdPath = cmdPath + tmpl.Extension
		}

		content := crud.RenderTemplate(tmpl, cmdPath)

		if err := crud.CreateFile(projectRoot, cmdPath, content, false); err != nil {
			return err
		}

		fmt.Printf("✓ Created %s command: %s\n", tmpl.Description, cmdPath)
		return nil
	},
}

func init() {
	makeCmdCmd.Flags().StringVar(&makeCmdLang, "lang", "js", "Script language (js, py)")
	rootCmd.AddCommand(makeCmdCmd)
}
