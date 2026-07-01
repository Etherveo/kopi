package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/Etherveo/kopi/internal/platform"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Report detected toolchains and platform tier",
	Long: `Runs diagnostic checks and reports:
- Current platform tier (desktop or mobile-termux)
- Detected toolchains and their paths
- Configuration status

Phase 0: read-only only. Phase 4+ adds --fix for auto-install.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Detect platform tier.
		tier := platform.DetectTier()
		fmt.Printf("🖥️  Platform: %s\n", platform.DescribeTier(tier))
		fmt.Println()

		// Detect toolchains.
		fmt.Println("🔧 Toolchains:")
		toolchains := platform.DetectToolchains()

		// Display in a fixed order.
		order := []string{"node", "npm", "python", "pip", "php", "composer", "go", "git"}
		for _, name := range order {
			info, ok := toolchains[name]
			if !ok {
				continue
			}
			if info.Found {
				fmt.Printf("  ✓ %-10s → %s\n", name, info.Path)
			} else {
				fmt.Printf("  ✗ %-10s   (not found)\n", name)
			}
		}

		fmt.Println()

		// Capability guard status.
		fmt.Println("🛡️  Capability Guard:")
		tags := []struct {
			tag  platform.CapabilityTag
			name string
		}{
			{platform.CapBgWatch, "bg-watch"},
			{platform.CapBgDaemon, "bg-daemon"},
			{platform.CapHeavyProcess, "heavy-process"},
			{platform.CapConcurrentMultiLang, "concurrent-multi-lang"},
			{platform.CapLargeArchive, "large-archive"},
		}

		for _, t := range tags {
			decision := platform.CheckCapability(tier, t.tag, false)
			symbol := "✓"
			switch decision {
			case platform.Warned:
				symbol = "⚠"
			case platform.Restricted:
				symbol = "🔒"
			case platform.Blocked:
				symbol = "🚫"
			}
			fmt.Printf("  %s %-24s → %s\n", symbol, t.name, decision)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(doctorCmd)
}
