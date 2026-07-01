package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/Etherveo/kopi/internal/config"
	"github.com/Etherveo/kopi/internal/crud"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Inspect or edit project configuration",
	Long:  "Use 'kopi config get <key>' or 'kopi config set <key> <value>' to manage kopi.config.json.",
}

var configGetCmd = &cobra.Command{
	Use:   "get <key>",
	Short: "Get a config value by dot-path",
	Long:  "Retrieves a value from kopi.config.json using dot-path notation (e.g. 'platform.mode').",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		key := args[0]

		projectRoot, err := crud.FindProjectRoot(".")
		if err != nil {
			return err
		}

		cfg, err := config.Load(projectRoot)
		if err != nil {
			return err
		}

		val, err := cfg.Get(key)
		if err != nil {
			return err
		}

		fmt.Println(val)
		return nil
	},
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a config value by dot-path",
	Long:  "Updates a value in kopi.config.json using dot-path notation (e.g. 'platform.mode desktop').",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		key := args[0]
		value := args[1]

		projectRoot, err := crud.FindProjectRoot(".")
		if err != nil {
			return err
		}

		cfg, err := config.Load(projectRoot)
		if err != nil {
			return err
		}

		if err := cfg.Set(key, value); err != nil {
			return err
		}

		if err := config.Save(projectRoot, cfg); err != nil {
			return err
		}

		fmt.Printf("✓ Set %s = %s\n", key, value)
		return nil
	},
}

func init() {
	configCmd.AddCommand(configGetCmd)
	configCmd.AddCommand(configSetCmd)
	rootCmd.AddCommand(configCmd)
}
