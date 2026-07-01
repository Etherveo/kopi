// Package config handles loading, validating, and modifying kopi.config.json.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config represents the top-level kopi.config.json structure (ARCHITECTURE.md §7).
type Config struct {
	Name     string          `json:"name"`
	Version  string          `json:"version"`
	Core     CoreConfig      `json:"core"`
	Platform PlatformConfig  `json:"platform"`
	Adapters AdaptersConfig  `json:"adapters"`
	Plugins  []string        `json:"plugins"`
}

// CoreConfig holds core-level configuration.
type CoreConfig struct {
	ScriptsDir  string `json:"scriptsDir"`
	CommandsDir string `json:"commandsDir"`
}

// PlatformConfig holds platform-related configuration.
type PlatformConfig struct {
	Mode     string         `json:"mode"`
	Override OverrideConfig `json:"override"`
}

// OverrideConfig holds platform override settings.
type OverrideConfig struct {
	AllowMobileUnsafe bool   `json:"allowMobileUnsafe"`
	AcknowledgedRiskAt *string `json:"acknowledgedRiskAt"`
}

// AdaptersConfig holds per-adapter enable/disable flags.
type AdaptersConfig struct {
	Node   *AdapterToggle `json:"node,omitempty"`
	Python *AdapterToggle `json:"python,omitempty"`
	PHP    *AdapterToggle `json:"php,omitempty"`
}

// AdapterToggle is a simple enabled flag for an adapter.
type AdapterToggle struct {
	Enabled bool `json:"enabled"`
}

// DefaultConfig returns a new Config with sensible defaults for a project.
func DefaultConfig(name string) Config {
	return Config{
		Name:    name,
		Version: "0.1.0",
		Core: CoreConfig{
			ScriptsDir:  "scripts",
			CommandsDir: "commands",
		},
		Platform: PlatformConfig{
			Mode: "auto",
			Override: OverrideConfig{
				AllowMobileUnsafe:  false,
				AcknowledgedRiskAt: nil,
			},
		},
		Adapters: AdaptersConfig{
			Node:   &AdapterToggle{Enabled: true},
			Python: &AdapterToggle{Enabled: true},
			PHP:    &AdapterToggle{Enabled: false},
		},
		Plugins: []string{},
	}
}

// Load reads and parses kopi.config.json from the given project root directory.
func Load(projectRoot string) (*Config, error) {
	configPath := filepath.Join(projectRoot, "kopi.config.json")

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("cannot read config: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("invalid config JSON: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

// Save writes the config as formatted JSON to kopi.config.json in the given directory.
func Save(projectRoot string, cfg *Config) error {
	configPath := filepath.Join(projectRoot, "kopi.config.json")

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("cannot marshal config: %w", err)
	}

	// Append a trailing newline.
	data = append(data, '\n')

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("cannot write config: %w", err)
	}

	return nil
}

// Validate checks required fields and valid values.
func (c *Config) Validate() error {
	if c.Name == "" {
		return fmt.Errorf("\"name\" is required")
	}

	validModes := map[string]bool{"auto": true, "desktop": true, "mobile-termux": true}
	if c.Platform.Mode != "" && !validModes[c.Platform.Mode] {
		return fmt.Errorf("invalid platform.mode %q (must be auto, desktop, or mobile-termux)", c.Platform.Mode)
	}

	return nil
}

// Get retrieves a value by dot-path notation (e.g. "platform.mode").
func (c *Config) Get(path string) (string, error) {
	// Convert to a generic map for dot-path traversal.
	data, err := c.toMap()
	if err != nil {
		return "", err
	}

	return getFromMap(data, path)
}

// Set updates a value by dot-path notation.
func (c *Config) Set(path, value string) error {
	data, err := c.toMap()
	if err != nil {
		return err
	}

	if err := setInMap(data, path, value); err != nil {
		return err
	}

	// Serialize back to Config struct.
	return c.fromMap(data)
}

// toMap converts the Config to a generic map for dot-path operations.
func (c *Config) toMap() (map[string]interface{}, error) {
	raw, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	var m map[string]interface{}
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	return m, nil
}

// fromMap rebuilds the Config from a generic map.
func (c *Config) fromMap(m map[string]interface{}) error {
	raw, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, c)
}

// getFromMap traverses a nested map using dot-separated keys.
func getFromMap(m map[string]interface{}, path string) (string, error) {
	parts := strings.Split(path, ".")

	var current interface{} = m

	for i, part := range parts {
		currentMap, ok := current.(map[string]interface{})
		if !ok {
			return "", fmt.Errorf("key %q is not a map (at segment %q)", strings.Join(parts[:i], "."), part)
		}

		val, exists := currentMap[part]
		if !exists {
			return "", fmt.Errorf("key %q not found", path)
		}

		current = val
	}

	// Format the final value.
	switch v := current.(type) {
	case string:
		return v, nil
	case bool:
		return strconv.FormatBool(v), nil
	case float64:
		// JSON numbers are float64.
		if v == float64(int64(v)) {
			return strconv.FormatInt(int64(v), 10), nil
		}
		return strconv.FormatFloat(v, 'f', -1, 64), nil
	case nil:
		return "null", nil
	default:
		// For nested objects/arrays, return as JSON.
		raw, err := json.Marshal(v)
		if err != nil {
			return "", err
		}
		return string(raw), nil
	}
}

// setInMap sets a value in a nested map using dot-separated keys.
func setInMap(m map[string]interface{}, path, value string) error {
	parts := strings.Split(path, ".")

	// Navigate to the parent of the target key.
	current := m
	for i := 0; i < len(parts)-1; i++ {
		next, ok := current[parts[i]]
		if !ok {
			// Create intermediate maps.
			newMap := make(map[string]interface{})
			current[parts[i]] = newMap
			current = newMap
			continue
		}
		nextMap, ok := next.(map[string]interface{})
		if !ok {
			return fmt.Errorf("key %q is not a map", strings.Join(parts[:i+1], "."))
		}
		current = nextMap
	}

	lastKey := parts[len(parts)-1]

	// Try to preserve the type of the existing value.
	if existing, ok := current[lastKey]; ok {
		switch existing.(type) {
		case bool:
			b, err := strconv.ParseBool(value)
			if err != nil {
				return fmt.Errorf("value %q is not a valid boolean for key %q", value, path)
			}
			current[lastKey] = b
			return nil
		case float64:
			f, err := strconv.ParseFloat(value, 64)
			if err != nil {
				return fmt.Errorf("value %q is not a valid number for key %q", value, path)
			}
			current[lastKey] = f
			return nil
		}
	}

	// Handle null.
	if value == "null" {
		current[lastKey] = nil
		return nil
	}

	// Handle booleans written explicitly.
	if value == "true" {
		current[lastKey] = true
		return nil
	}
	if value == "false" {
		current[lastKey] = false
		return nil
	}

	// Default: store as string.
	current[lastKey] = value
	return nil
}
