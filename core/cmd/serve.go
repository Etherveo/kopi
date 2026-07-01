package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the development server",
	Long: `Starts the development server using the detected adapter's "serve" lifecycle verb.

For a Node project: resolves to "npm run dev" (via node-adapter).
For a Python project: resolves to "python3 -m http.server" (via python-adapter).`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectRoot, reg, err := getProjectAndRegistry()
		if err != nil {
			return err
		}

		fmt.Println("🚀 Starting development server...")
		return runLifecycleVerb(projectRoot, reg, "serve", nil)
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
}
