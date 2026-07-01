// Package exec provides a naive process executor for kopi run.
// Phase 0: hardcoded extension→runtime mapping (.js→node, .py→python3).
// Phase 1+ will replace this with the full Adapter Contract.
//
// SECURITY (ARCHITECTURE.md §13): user-supplied values are always passed as
// discrete os/exec arguments, never shell-string-concatenated.
package exec

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// RuntimeMapping maps file extensions to their runtime commands.
// Phase 0: naive, hardcoded. Phase 1+ uses adapter lifecycle verbs.
var RuntimeMapping = map[string]string{
	".js":  "node",
	".py":  "python3",
	".sh":  "sh",
	".bat": "cmd",
	".ps1": "powershell",
}

func init() {
	// On Windows, python3 isn't always available; python is more common.
	if runtime.GOOS == "windows" {
		RuntimeMapping[".py"] = "python"
	}
}

// RunScript executes a script file, passing through stdin/stdout/stderr.
// It resolves the runtime from the file extension using the naive mapping.
// Additional args are passed directly to the script.
func RunScript(scriptPath string, args []string) error {
	ext := strings.ToLower(filepath.Ext(scriptPath))

	runtimeBin, ok := RuntimeMapping[ext]
	if !ok {
		return fmt.Errorf("no runtime mapping for extension %q — supported: %s",
			ext, supportedExtensions())
	}

	// Build the command: runtime + script path + extra args.
	// SECURITY: arguments are passed as discrete entries, not concatenated.
	cmdArgs := append([]string{scriptPath}, args...)
	cmd := exec.Command(runtimeBin, cmdArgs...)

	// Pass through stdio directly (ARCHITECTURE.md §8.2).
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Run in the script's directory.
	cmd.Dir = filepath.Dir(scriptPath)

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return fmt.Errorf("script exited with code %d", exitErr.ExitCode())
		}
		return fmt.Errorf("failed to execute %q with %q: %w", scriptPath, runtimeBin, err)
	}

	return nil
}

// FindScript searches for a script by bare name in the given directories.
// It tries the name as-is first, then appends each known extension.
func FindScript(name string, searchDirs []string) (string, error) {
	// If the name already has an extension and exists, use it directly.
	if filepath.Ext(name) != "" {
		for _, dir := range searchDirs {
			candidate := filepath.Join(dir, name)
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				return candidate, nil
			}
		}
	}

	// Try appending each known extension.
	for _, dir := range searchDirs {
		for ext := range RuntimeMapping {
			candidate := filepath.Join(dir, name+ext)
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				return candidate, nil
			}
		}
	}

	return "", fmt.Errorf("script %q not found in: %s", name, strings.Join(searchDirs, ", "))
}

func supportedExtensions() string {
	exts := make([]string, 0, len(RuntimeMapping))
	for ext := range RuntimeMapping {
		exts = append(exts, ext)
	}
	return strings.Join(exts, ", ")
}

// RunCommand executes a pre-resolved command (binary + args) in the given
// working directory. Used by adapter lifecycle verb execution.
// Stdin/stdout/stderr are passed through directly (ARCHITECTURE.md §8.2).
func RunCommand(cmdParts []string, workDir string) error {
	if len(cmdParts) == 0 {
		return fmt.Errorf("empty command")
	}

	cmd := exec.Command(cmdParts[0], cmdParts[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Dir = workDir

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return fmt.Errorf("command exited with code %d", exitErr.ExitCode())
		}
		return fmt.Errorf("failed to execute %q: %w", cmdParts[0], err)
	}

	return nil
}
