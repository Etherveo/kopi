package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Build the project",
	Long: `Builds the project using the detected adapter's "build" lifecycle verb.

For a Node project: resolves to "npm run build" (via node-adapter).`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectRoot, reg, err := getProjectAndRegistry()
		if err != nil {
			return err
		}

		fmt.Println("📦 Building project...")
		return runLifecycleVerb(projectRoot, reg, "build", nil)
	},
}

func init() {
	rootCmd.AddCommand(buildCmd)
}
