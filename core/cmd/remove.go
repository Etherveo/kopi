package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Etherveo/kopi/internal/crud"
)

var removeCmd = &cobra.Command{
	Use:   "remove <path>",
	Short: "Remove a file and prune empty parent directories",
	Long: `Deletes the specified file and then removes any parent directories that become
empty, up to (but not including) the project root.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		filePath := args[0]

		projectRoot, err := crud.FindProjectRoot(".")
		if err != nil {
			return err
		}

		// Confirm deletion.
		fmt.Printf("Remove %q? [y/N] ", filePath)
		reader := bufio.NewReader(os.Stdin)
		answer, _ := reader.ReadString('\n')
		answer = strings.TrimSpace(strings.ToLower(answer))
		if answer != "y" && answer != "yes" {
			fmt.Println("Cancelled.")
			return nil
		}

		if err := crud.RemoveFile(projectRoot, filePath); err != nil {
			return err
		}

		fmt.Printf("✓ Removed %s\n", filePath)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)
}
