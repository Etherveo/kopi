package cmd

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Etherveo/kopi/internal/config"
	"github.com/Etherveo/kopi/internal/crud"
)

var archiveMode string

// defaultExcludes lists patterns excluded from archives by default.
// Covers node_modules, .git, cache dirs, and secret files (ARCHITECTURE.md §13).
var defaultExcludes = []string{
	"node_modules",
	".git",
	".env",
	".env.local",
	".env.production",
	".env.staging",
	"__pycache__",
	".pytest_cache",
	".mypy_cache",
	"vendor",
	".venv",
	"venv",
	".idea",
	".vscode",
	"*.pem",
	"*.key",
	"*.p12",
	"id_rsa",
	"id_ed25519",
}

var archiveCmd = &cobra.Command{
	Use:   "archive",
	Short: "Zip the project",
	Long: `Creates a zip archive of the project. Three modes available:

  full     — archive everything (only excludes .git)
  exclude  — archive with default exclusions (node_modules, .git, cache, secrets)
  folder   — archive a specific subdirectory

Default mode is "exclude".`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectRoot, err := crud.FindProjectRoot(".")
		if err != nil {
			return err
		}

		cfg, err := config.Load(projectRoot)
		if err != nil {
			return fmt.Errorf("cannot load config: %w", err)
		}

		// Determine archive target.
		var sourceDir string
		if archiveMode == "folder" {
			if len(args) == 0 {
				return fmt.Errorf("--mode=folder requires a path argument")
			}
			resolved, err := crud.SafeResolve(projectRoot, args[0])
			if err != nil {
				return err
			}
			sourceDir = resolved
		} else {
			sourceDir = projectRoot
		}

		// Generate output filename.
		timestamp := time.Now().Format("20060102-150405")
		archiveName := fmt.Sprintf("%s-%s.zip", cfg.Name, timestamp)
		archivePath := filepath.Join(projectRoot, archiveName)

		// Build exclusion list.
		var excludes []string
		if archiveMode == "full" {
			excludes = []string{".git"} // Even full mode excludes .git
		} else {
			excludes = defaultExcludes
		}

		// Create the archive.
		count, err := createArchive(sourceDir, archivePath, excludes)
		if err != nil {
			return fmt.Errorf("archive failed: %w", err)
		}

		// Get file size.
		info, _ := os.Stat(archivePath)
		size := formatSize(info.Size())

		fmt.Printf("✓ Archived %d files → %s (%s)\n", count, archiveName, size)
		return nil
	},
}

func createArchive(sourceDir, archivePath string, excludes []string) (int, error) {
	outFile, err := os.Create(archivePath)
	if err != nil {
		return 0, err
	}
	defer outFile.Close()

	w := zip.NewWriter(outFile)
	defer w.Close()

	count := 0

	err = filepath.Walk(sourceDir, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		// Skip the archive file itself.
		if path == archivePath {
			return nil
		}

		relPath, err := filepath.Rel(sourceDir, path)
		if err != nil {
			return err
		}

		// Check exclusions.
		if shouldExclude(relPath, info, excludes) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Skip directories (they're created implicitly by file entries).
		if info.IsDir() {
			return nil
		}

		// Use forward slashes in the archive.
		archivePath := strings.ReplaceAll(relPath, "\\", "/")

		header := &zip.FileHeader{
			Name:     archivePath,
			Method:   zip.Deflate,
			Modified: info.ModTime(),
		}

		writer, err := w.CreateHeader(header)
		if err != nil {
			return err
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		_, err = io.Copy(writer, file)
		if err != nil {
			return err
		}

		count++
		return nil
	})

	return count, err
}

func shouldExclude(relPath string, info os.FileInfo, excludes []string) bool {
	name := info.Name()
	for _, pattern := range excludes {
		// Check if the pattern has a wildcard.
		if strings.Contains(pattern, "*") {
			if matched, _ := filepath.Match(pattern, name); matched {
				return true
			}
			continue
		}
		// Exact name match (works for both files and directories).
		if name == pattern {
			return true
		}
	}
	return false
}

func formatSize(bytes int64) string {
	const (
		kb = 1024
		mb = kb * 1024
		gb = mb * 1024
	)
	switch {
	case bytes >= gb:
		return fmt.Sprintf("%.1f GB", float64(bytes)/float64(gb))
	case bytes >= mb:
		return fmt.Sprintf("%.1f MB", float64(bytes)/float64(mb))
	case bytes >= kb:
		return fmt.Sprintf("%.1f KB", float64(bytes)/float64(kb))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

func init() {
	archiveCmd.Flags().StringVar(&archiveMode, "mode", "exclude", "Archive mode: full, exclude, folder")
	rootCmd.AddCommand(archiveCmd)
}
