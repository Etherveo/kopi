package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Etherveo/kopi/internal/crud"
)

var listCmd = &cobra.Command{
	Use:   "list [path]",
	Short: "Recursively list files and directories",
	Long: `Lists all files and directories recursively under the given path (or the
project root if no path is given).

This command fixes the laravel-py non-recursive discovery bug by always
performing a full recursive walk.`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectRoot, err := crud.FindProjectRoot(".")
		if err != nil {
			return err
		}

		listPath := "."
		if len(args) > 0 {
			listPath = args[0]
		}

		entries, err := crud.ListRecursive(projectRoot, listPath)
		if err != nil {
			return err
		}

		if len(entries) == 0 {
			fmt.Println("(empty)")
			return nil
		}

		for _, entry := range entries {
			prefix := "  "
			if entry.IsDir {
				prefix = "📁"
			} else {
				prefix = "📄"
			}

			// Show indentation based on depth.
			depth := strings.Count(entry.Path, "/")
			indent := strings.Repeat("  ", depth)

			if entry.IsDir {
				fmt.Printf("%s%s %s/\n", indent, prefix, lastSegment(entry.Path))
			} else {
				fmt.Printf("%s%s %s\n", indent, prefix, lastSegment(entry.Path))
			}
		}

		fmt.Printf("\n%d items total\n", len(entries))
		return nil
	},
}

func lastSegment(path string) string {
	parts := strings.Split(path, "/")
	return parts[len(parts)-1]
}

func init() {
	rootCmd.AddCommand(listCmd)
}
