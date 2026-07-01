package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/Etherveo/kopi/internal/crud"
)

var makeFileForce bool

var makeFileCmd = &cobra.Command{
	Use:   "make:file <path>",
	Short: "Create a file from a template",
	Long: `Creates a new file at the specified path using a language-appropriate template
with placeholder substitution. Refuses to overwrite existing files unless --force is set.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		filePath := args[0]

		projectRoot, err := crud.FindProjectRoot(".")
		if err != nil {
			return err
		}

		// Get the appropriate template.
		tmpl := crud.GetFileTemplate(filePath)
		content := crud.RenderTemplate(tmpl, filePath)

		// Create the file.
		if err := crud.CreateFile(projectRoot, filePath, content, makeFileForce); err != nil {
			return err
		}

		fmt.Printf("✓ Created %s\n", filePath)
		if tmpl.Description != "" {
			fmt.Printf("  → Template: %s\n", tmpl.Description)
		}
		return nil
	},
}

func init() {
	makeFileCmd.Flags().BoolVarP(&makeFileForce, "force", "f", false, "Overwrite existing file")
	rootCmd.AddCommand(makeFileCmd)
}
