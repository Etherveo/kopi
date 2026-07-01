// Package registry handles adapter and plugin discovery and loading.
// ARCHITECTURE.md §8: Adapter Contract — manifest loading, detection, lifecycle verb resolution.
package registry

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// AdapterManifest represents an adapter.json file per ARCHITECTURE.md §8.1.
type AdapterManifest struct {
	Name         string                      `json:"name"`
	Version      string                      `json:"version"`
	Detect       DetectConfig                `json:"detect"`
	Binary       string                      `json:"binary"`
	MinVersion   string                      `json:"minVersion"`
	Lifecycle    map[string]LifecycleCommand `json:"lifecycle"`
	Capabilities []string                    `json:"capabilities"`
}

// DetectConfig defines how Core decides a folder "is" a project of this language.
type DetectConfig struct {
	AnyFile []string `json:"anyFile"`
}

// LifecycleCommand represents a single lifecycle verb's execution config.
type LifecycleCommand struct {
	Run string `json:"run"`
}

// RequiredVerbs are the 5 verbs every adapter must implement per §8.
var RequiredVerbs = []string{"new", "run", "test", "build", "serve"}

// Registry holds all loaded adapter manifests.
type Registry struct {
	Adapters    map[string]*AdapterManifest
	adapterRoot string
}

// NewRegistry creates a registry that loads adapters from the given root directory.
// The adaptersRoot should be the top-level `adapters/` directory.
func NewRegistry(adaptersRoot string) *Registry {
	return &Registry{
		Adapters:    make(map[string]*AdapterManifest),
		adapterRoot: adaptersRoot,
	}
}

// LoadAll discovers and loads all adapter manifests from the adapters directory.
func (r *Registry) LoadAll() error {
	entries, err := os.ReadDir(r.adapterRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // No adapters directory yet — not an error.
		}
		return fmt.Errorf("cannot read adapters directory: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		manifestPath := filepath.Join(r.adapterRoot, entry.Name(), "adapter.json")
		manifest, err := LoadManifest(manifestPath)
		if err != nil {
			// Log but don't fail — one bad adapter shouldn't break everything.
			fmt.Fprintf(os.Stderr, "Warning: skipping adapter %q: %v\n", entry.Name(), err)
			continue
		}

		r.Adapters[manifest.Name] = manifest
	}

	return nil
}

// LoadManifest reads and parses a single adapter.json file.
func LoadManifest(path string) (*AdapterManifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read manifest: %w", err)
	}

	var manifest AdapterManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("invalid manifest JSON: %w", err)
	}

	if err := manifest.Validate(); err != nil {
		return nil, fmt.Errorf("manifest validation failed: %w", err)
	}

	return &manifest, nil
}

// Validate checks that a manifest has all required fields and lifecycle verbs.
func (m *AdapterManifest) Validate() error {
	if m.Name == "" {
		return fmt.Errorf("adapter name is required")
	}
	if m.Binary == "" {
		return fmt.Errorf("adapter binary is required")
	}
	if m.Lifecycle == nil {
		return fmt.Errorf("lifecycle verbs are required")
	}

	for _, verb := range RequiredVerbs {
		if _, ok := m.Lifecycle[verb]; !ok {
			return fmt.Errorf("missing required lifecycle verb %q", verb)
		}
	}

	return nil
}

// DetectAdapter inspects a project directory and returns the first adapter
// whose detect.anyFile pattern matches a file in the directory.
// Returns nil if no adapter matches.
func (r *Registry) DetectAdapter(projectDir string) *AdapterManifest {
	for _, adapter := range r.Adapters {
		if adapterMatchesProject(adapter, projectDir) {
			return adapter
		}
	}
	return nil
}

// GetAdapter returns an adapter by name, or nil if not found.
func (r *Registry) GetAdapter(name string) *AdapterManifest {
	return r.Adapters[name]
}

// adapterMatchesProject checks if any of the adapter's detect.anyFile patterns
// match files in the project directory.
func adapterMatchesProject(adapter *AdapterManifest, projectDir string) bool {
	for _, pattern := range adapter.Detect.AnyFile {
		candidate := filepath.Join(projectDir, pattern)
		if _, err := os.Stat(candidate); err == nil {
			return true
		}
	}
	return false
}

// ResolveVerb looks up a lifecycle verb and interpolates variables.
// Supported variables: {file}, {name}
// Returns the command parts (binary + args) as a slice, suitable for os/exec.
//
// SECURITY (ARCHITECTURE.md §13): variables are interpolated into discrete
// arguments, never shell-concatenated.
func (m *AdapterManifest) ResolveVerb(verb string, vars map[string]string) ([]string, error) {
	lc, ok := m.Lifecycle[verb]
	if !ok {
		return nil, fmt.Errorf("adapter %q does not support verb %q", m.Name, verb)
	}

	// Split the run command into parts.
	parts := splitCommand(lc.Run)
	if len(parts) == 0 {
		return nil, fmt.Errorf("empty command for verb %q in adapter %q", verb, m.Name)
	}

	// Interpolate variables in each part.
	for i, part := range parts {
		for key, val := range vars {
			parts[i] = strings.ReplaceAll(parts[i], "{"+key+"}", val)
		}
		// Verify no unresolved placeholders remain.
		if strings.Contains(parts[i], "{") && strings.Contains(parts[i], "}") {
			// Only warn about known placeholder patterns, not arbitrary braces.
			if strings.Contains(parts[i], "{file}") || strings.Contains(parts[i], "{name}") {
				return nil, fmt.Errorf("unresolved variable in verb %q: %s", verb, parts[i])
			}
		}
		_ = part
	}

	return parts, nil
}

// splitCommand splits a command string into parts, respecting quoted strings.
// e.g. "npm run dev" → ["npm", "run", "dev"]
// e.g. "node {file}" → ["node", "{file}"]
func splitCommand(cmd string) []string {
	var parts []string
	var current strings.Builder
	inQuote := false
	quoteChar := byte(0)

	for i := 0; i < len(cmd); i++ {
		c := cmd[i]

		if inQuote {
			if c == quoteChar {
				inQuote = false
			} else {
				current.WriteByte(c)
			}
			continue
		}

		if c == '"' || c == '\'' {
			inQuote = true
			quoteChar = c
			continue
		}

		if c == ' ' || c == '\t' {
			if current.Len() > 0 {
				parts = append(parts, current.String())
				current.Reset()
			}
			continue
		}

		current.WriteByte(c)
	}

	if current.Len() > 0 {
		parts = append(parts, current.String())
	}

	return parts
}

// FindAdaptersRoot returns the adapters directory path relative to the project.
// It searches upward from the kopi binary's location, or uses a path relative
// to the project root if available.
func FindAdaptersRoot(projectRoot string) string {
	// First check next to the project root.
	candidate := filepath.Join(projectRoot, "adapters")
	if info, err := os.Stat(candidate); err == nil && info.IsDir() {
		return candidate
	}

	// Check relative to the executable.
	if exe, err := os.Executable(); err == nil {
		candidate = filepath.Join(filepath.Dir(exe), "adapters")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}

	// Default: relative to project root (may not exist yet).
	return filepath.Join(projectRoot, "adapters")
}
