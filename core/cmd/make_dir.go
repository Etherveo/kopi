package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/Etherveo/kopi/internal/crud"
)

var makeDirCmd = &cobra.Command{
	Use:   "make:dir <path>",
	Short: "Create a directory (with parents)",
	Long:  "Creates a directory including all parent directories (like mkdir -p).",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dirPath := args[0]

		projectRoot, err := crud.FindProjectRoot(".")
		if err != nil {
			return err
		}

		if err := crud.CreateDir(projectRoot, dirPath); err != nil {
			return err
		}

		fmt.Printf("✓ Created directory %s\n", dirPath)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(makeDirCmd)
}
