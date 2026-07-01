package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Etherveo/kopi/internal/crud"
	"github.com/Etherveo/kopi/internal/exec"
	"github.com/Etherveo/kopi/internal/registry"
)

// getProjectAndRegistry returns the project root and a loaded adapter registry.
// Used by commands that need adapter awareness.
func getProjectAndRegistry() (string, *registry.Registry, error) {
	projectRoot, err := crud.FindProjectRoot(".")
	if err != nil {
		return "", nil, err
	}

	adaptersRoot := registry.FindAdaptersRoot(projectRoot)
	reg := registry.NewRegistry(adaptersRoot)
	if err := reg.LoadAll(); err != nil {
		// Non-fatal — warn but continue.
		fmt.Fprintf(os.Stderr, "Warning: could not load adapters: %v\n", err)
	}

	return projectRoot, reg, nil
}

// runLifecycleVerb detects the adapter and runs the given verb.
// Falls back to naive execution if no adapter matches.
func runLifecycleVerb(projectRoot string, reg *registry.Registry, verb string, vars map[string]string) error {
	adapter := reg.DetectAdapter(projectRoot)
	if adapter == nil {
		return fmt.Errorf("no adapter detected for this project (no matching project files found)")
	}

	cmdParts, err := adapter.ResolveVerb(verb, vars)
	if err != nil {
		return err
	}

	fmt.Printf("⚡ [%s] %s\n", adapter.Name, joinParts(cmdParts))
	return exec.RunCommand(cmdParts, projectRoot)
}

// runLifecycleVerbOrFallback tries the adapter first, falls back to naive mapping.
func runLifecycleVerbOrFallback(projectRoot string, reg *registry.Registry, verb string, vars map[string]string, scriptPath string, scriptArgs []string) error {
	adapter := reg.DetectAdapter(projectRoot)
	if adapter != nil {
		cmdParts, err := adapter.ResolveVerb(verb, vars)
		if err == nil {
			fmt.Printf("⚡ [%s] %s\n", adapter.Name, joinParts(cmdParts))
			return exec.RunCommand(cmdParts, projectRoot)
		}
		// Fall through to naive if verb resolution fails.
	}

	// Fallback: Phase 0 naive mapping.
	if scriptPath != "" {
		return exec.RunScript(scriptPath, scriptArgs)
	}

	return fmt.Errorf("no adapter detected and no script path provided")
}

func joinParts(parts []string) string {
	result := ""
	for i, p := range parts {
		if i > 0 {
			result += " "
		}
		if containsSpace(p) {
			result += "\"" + p + "\""
		} else {
			result += p
		}
	}
	return result
}

func containsSpace(s string) bool {
	for _, c := range s {
		if c == ' ' {
			return true
		}
	}
	return false
}

// findAdaptersFromExe looks for an adapters/ directory relative to the executable.
func findAdaptersFromExe() string {
	if exe, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(exe), "adapters")
	}
	return ""
}
