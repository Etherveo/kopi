package crud

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// CreateFile creates a file at the given path relative to projectRoot.
// If the file already exists and force is false, it returns an error.
// Parent directories are created automatically.
func CreateFile(projectRoot, filePath string, content string, force bool) error {
	resolved, err := SafeResolve(projectRoot, filePath)
	if err != nil {
		return err
	}

	// Check if file already exists.
	if _, err := os.Stat(resolved); err == nil && !force {
		return fmt.Errorf("file %q already exists (use --force to overwrite)", filePath)
	}

	// Ensure parent directories exist.
	dir := filepath.Dir(resolved)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("cannot create parent directories for %q: %w", filePath, err)
	}

	// Write the file.
	if err := os.WriteFile(resolved, []byte(content), 0644); err != nil {
		return fmt.Errorf("cannot write file %q: %w", filePath, err)
	}

	return nil
}

// CreateDir creates a directory (with parents) at the given path relative to projectRoot.
func CreateDir(projectRoot, dirPath string) error {
	resolved, err := SafeResolve(projectRoot, dirPath)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(resolved, 0755); err != nil {
		return fmt.Errorf("cannot create directory %q: %w", dirPath, err)
	}

	return nil
}

// RemoveFile removes a file at the given path relative to projectRoot,
// then prunes empty parent directories up to (but not including) projectRoot.
func RemoveFile(projectRoot, filePath string) error {
	resolved, err := SafeResolve(projectRoot, filePath)
	if err != nil {
		return err
	}

	absRoot, err := filepath.Abs(projectRoot)
	if err != nil {
		return fmt.Errorf("cannot resolve project root: %w", err)
	}

	// Don't allow removing the project root itself.
	if normalizeForComparison(resolved) == normalizeForComparison(absRoot) {
		return fmt.Errorf("cannot remove the project root itself")
	}

	// Remove the target.
	if err := os.Remove(resolved); err != nil {
		return fmt.Errorf("cannot remove %q: %w", filePath, err)
	}

	// Prune empty parent directories up to project root.
	pruneEmptyParents(resolved, absRoot)

	return nil
}

// pruneEmptyParents walks up from the removed file's parent dir and removes
// each empty directory until hitting the project root.
func pruneEmptyParents(removedPath, projectRoot string) {
	dir := filepath.Dir(removedPath)
	normalizedRoot := normalizeForComparison(projectRoot)

	for {
		normalizedDir := normalizeForComparison(dir)
		if normalizedDir == normalizedRoot {
			break
		}

		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) > 0 {
			break
		}

		if err := os.Remove(dir); err != nil {
			break
		}

		dir = filepath.Dir(dir)
	}
}

// CleanDir empties a directory's contents at the given path relative to projectRoot.
// If recursive is true, all nested contents are removed. Otherwise only files
// in the immediate directory are removed. The directory itself is preserved.
func CleanDir(projectRoot, dirPath string, recursive bool) error {
	resolved, err := SafeResolve(projectRoot, dirPath)
	if err != nil {
		return err
	}

	info, err := os.Stat(resolved)
	if err != nil {
		return fmt.Errorf("cannot access %q: %w", dirPath, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%q is not a directory", dirPath)
	}

	entries, err := os.ReadDir(resolved)
	if err != nil {
		return fmt.Errorf("cannot read directory %q: %w", dirPath, err)
	}

	for _, entry := range entries {
		entryPath := filepath.Join(resolved, entry.Name())
		if recursive || !entry.IsDir() {
			if err := os.RemoveAll(entryPath); err != nil {
				return fmt.Errorf("cannot remove %q: %w", entry.Name(), err)
			}
		}
	}

	return nil
}

// FileEntry represents a file or directory found during listing.
type FileEntry struct {
	Path  string // relative path from the listing root
	IsDir bool
	Size  int64
}

// ListRecursive lists all files and directories recursively under the given
// path, relative to projectRoot. This fixes the laravel-py non-recursive
// discovery bug.
func ListRecursive(projectRoot, listPath string) ([]FileEntry, error) {
	resolved, err := SafeResolve(projectRoot, listPath)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(resolved)
	if err != nil {
		return nil, fmt.Errorf("cannot access %q: %w", listPath, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%q is not a directory", listPath)
	}

	var entries []FileEntry

	err = filepath.WalkDir(resolved, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		// Skip the root directory itself.
		if path == resolved {
			return nil
		}

		relPath, err := filepath.Rel(resolved, path)
		if err != nil {
			return err
		}

		// Normalize to forward slashes for consistent output.
		relPath = strings.ReplaceAll(relPath, "\\", "/")

		entry := FileEntry{
			Path:  relPath,
			IsDir: d.IsDir(),
		}

		if !d.IsDir() {
			if info, err := d.Info(); err == nil {
				entry.Size = info.Size()
			}
		}

		entries = append(entries, entry)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("error walking %q: %w", listPath, err)
	}

	return entries, nil
}

// FindProjectRoot walks up from startDir looking for a kopi.config.json file.
// Returns the directory containing it, or an error if not found.
func FindProjectRoot(startDir string) (string, error) {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return "", fmt.Errorf("cannot resolve start directory: %w", err)
	}

	for {
		configPath := filepath.Join(dir, "kopi.config.json")
		if _, err := os.Stat(configPath); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			// Reached filesystem root without finding config.
			return "", fmt.Errorf("no kopi.config.json found (not inside a kopi project)")
		}
		dir = parent
	}
}
