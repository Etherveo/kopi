// Package crud provides file/folder CRUD primitives and path-safety guards.
package crud

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// SafeResolve resolves userPath relative to projectRoot and ensures the result
// stays within projectRoot. Returns the cleaned absolute path or an error if
// the path would escape the project boundary.
//
// This is the shared path-safety guard from ARCHITECTURE.md §13 / §4 tenet #3.
// Every CRUD operation must call this before touching the filesystem.
func SafeResolve(projectRoot, userPath string) (string, error) {
	if projectRoot == "" {
		return "", fmt.Errorf("project root cannot be empty")
	}

	// Clean and absolutize the project root first.
	absRoot, err := filepath.Abs(projectRoot)
	if err != nil {
		return "", fmt.Errorf("cannot resolve project root: %w", err)
	}

	// Resolve the user path relative to the project root.
	var target string
	if filepath.IsAbs(userPath) {
		target = filepath.Clean(userPath)
	} else {
		target = filepath.Clean(filepath.Join(absRoot, userPath))
	}

	// Absolutize the target to resolve any remaining .. components.
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return "", fmt.Errorf("cannot resolve path %q: %w", userPath, err)
	}

	// Normalize both paths for comparison.
	normalizedRoot := normalizeForComparison(absRoot)
	normalizedTarget := normalizeForComparison(absTarget)

	// The target must be the root itself or a child of it.
	if normalizedTarget == normalizedRoot {
		return absTarget, nil
	}

	// Ensure target is a subdirectory of root by checking the prefix
	// with a path separator to avoid partial matches (e.g. /project-extra
	// should not match /project).
	rootPrefix := normalizedRoot + string(filepath.Separator)
	if !strings.HasPrefix(normalizedTarget, rootPrefix) {
		return "", fmt.Errorf("path %q resolves outside project root %q (traversal blocked)", userPath, absRoot)
	}

	return absTarget, nil
}

// SafeResolveSymlink is like SafeResolve but also evaluates symlinks, catching
// symlink-based escapes. Use this when the target already exists on disk.
func SafeResolveSymlink(projectRoot, userPath string) (string, error) {
	// First do the basic resolve.
	resolved, err := SafeResolve(projectRoot, userPath)
	if err != nil {
		return "", err
	}

	// If the path exists, evaluate symlinks and re-check containment.
	if _, statErr := os.Lstat(resolved); statErr == nil {
		real, err := filepath.EvalSymlinks(resolved)
		if err != nil {
			return "", fmt.Errorf("cannot evaluate symlinks for %q: %w", resolved, err)
		}

		absReal, err := filepath.Abs(real)
		if err != nil {
			return "", fmt.Errorf("cannot absolutize resolved symlink %q: %w", real, err)
		}

		// Re-evaluate the project root through symlinks too.
		absRoot, _ := filepath.Abs(projectRoot)
		realRoot, err := filepath.EvalSymlinks(absRoot)
		if err != nil {
			// If root itself can't be resolved, use the original.
			realRoot = absRoot
		}

		normalizedRoot := normalizeForComparison(realRoot)
		normalizedReal := normalizeForComparison(absReal)

		if normalizedReal != normalizedRoot {
			rootPrefix := normalizedRoot + string(filepath.Separator)
			if !strings.HasPrefix(normalizedReal, rootPrefix) {
				return "", fmt.Errorf("path %q resolves via symlink to %q which is outside project root (traversal blocked)", userPath, absReal)
			}
		}

		return absReal, nil
	}

	return resolved, nil
}

// normalizeForComparison lowercases on Windows (case-insensitive FS) and
// cleans the path for reliable prefix comparison.
func normalizeForComparison(p string) string {
	cleaned := filepath.Clean(p)
	// On Windows, filesystem paths are case-insensitive.
	if os.PathSeparator == '\\' {
		cleaned = strings.ToLower(cleaned)
	}
	return cleaned
}
