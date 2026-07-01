package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Etherveo/kopi/internal/crud"
)

var (
	cleanRecursive bool
	cleanYes       bool
)

var cleanCmd = &cobra.Command{
	Use:   "clean <path>",
	Short: "Empty a folder's contents",
	Long: `Removes all contents of a directory, with path-containment guard and
confirmation prompt. The directory itself is preserved.

Use --recursive to remove nested directories as well. Use --yes to skip the
confirmation prompt.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dirPath := args[0]

		projectRoot, err := crud.FindProjectRoot(".")
		if err != nil {
			return err
		}

		// Path safety check (this happens inside CleanDir too, but we want
		// to give a clear error before the confirmation prompt).
		if _, err := crud.SafeResolve(projectRoot, dirPath); err != nil {
			return err
		}

		// Confirmation unless --yes.
		if !cleanYes {
			mode := "files"
			if cleanRecursive {
				mode = "all contents (recursive)"
			}
			fmt.Printf("Clean %s of %q? [y/N] ", mode, dirPath)
			reader := bufio.NewReader(os.Stdin)
			answer, _ := reader.ReadString('\n')
			answer = strings.TrimSpace(strings.ToLower(answer))
			if answer != "y" && answer != "yes" {
				fmt.Println("Cancelled.")
				return nil
			}
		}

		if err := crud.CleanDir(projectRoot, dirPath, cleanRecursive); err != nil {
			return err
		}

		fmt.Printf("✓ Cleaned %s\n", dirPath)
		return nil
	},
}

func init() {
	cleanCmd.Flags().BoolVarP(&cleanRecursive, "recursive", "r", false, "Also remove nested directories")
	cleanCmd.Flags().BoolVarP(&cleanYes, "yes", "y", false, "Skip confirmation prompt")
	rootCmd.AddCommand(cleanCmd)
}
