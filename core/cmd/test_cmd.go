package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var testCmd = &cobra.Command{
	Use:   "test",
	Short: "Run project tests",
	Long: `Runs tests using the detected adapter's "test" lifecycle verb.

For a Node project: resolves to "npm test" (via node-adapter).
For a Python project: resolves to "python3 -m pytest" (via python-adapter).`,
	Args:               cobra.ArbitraryArgs,
	DisableFlagParsing: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectRoot, reg, err := getProjectAndRegistry()
		if err != nil {
			return err
		}

		fmt.Println("🧪 Running tests...")
		return runLifecycleVerb(projectRoot, reg, "test", nil)
	},
}

func init() {
	rootCmd.AddCommand(testCmd)
}
