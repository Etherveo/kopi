// Package menu provides the Core-owned interactive nested-folder menu.
// Migrated from laravel-js/app.js per ARCHITECTURE.md D-002:
// "Core owns CRUD and the menu, fully language-agnostic."
//
// The menu shows commands discovered from the commands/ directory tree.
// Navigation uses the same UX as the legacy prototype:
//   - Number selection to run a command
//   - "00" to open nested folder categories
//   - "0" to go back / exit
//   - "esc" to return to root
package menu

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// CommandEntry represents a discovered command script.
type CommandEntry struct {
	Key         string // filename without extension
	Name        string // display name (kebab → Title Case)
	Description string // from file comment, if extractable
	FilePath    string // absolute path to the script file
}

// menuState tracks the navigation stack.
type menuState struct {
	mode  string   // "root", "categories", "folder"
	parts []string // path segments relative to commands dir
}

// Runner is a function that executes a discovered command.
// Provided by the caller so the menu doesn't depend on exec internals.
type Runner func(entry CommandEntry) error

// Options configures the interactive menu.
type Options struct {
	CommandsDir string // absolute path to the commands directory
	ProjectRoot string // absolute path to the project root
	Runner      Runner // function to execute a selected command
}

// dirHasCommandsCache caches whether directories contain commands.
var dirHasCommandsCache = make(map[string]bool)

// Run launches the interactive menu loop.
func Run(opts Options) error {
	if opts.CommandsDir == "" {
		return fmt.Errorf("commands directory not specified")
	}

	reader := bufio.NewReader(os.Stdin)
	stack := []menuState{{mode: "root", parts: []string{}}}

	// Reset cache each run.
	dirHasCommandsCache = make(map[string]bool)

	for {
		current := stack[len(stack)-1]
		dirPath := filepath.Join(opts.CommandsDir, filepath.Join(current.parts...))

		commands, folders, err := discoverDir(dirPath)
		if err != nil {
			// If the directory doesn't exist, show empty.
			commands = nil
			folders = nil
		}

		// Render the appropriate menu.
		switch current.mode {
		case "root":
			printRootMenu(commands, folders, current.parts)
		case "categories":
			printCategoryMenu(folders, current.parts)
		default: // "folder"
			printFolderMenu(commands, folders, current.parts)
		}

		// Read input.
		fmt.Print("\nPilih menu: ")
		input, err := reader.ReadString('\n')
		if err != nil {
			return nil // EOF / stdin closed
		}
		input = strings.TrimSpace(input)

		// ESC → return to root.
		if strings.ToLower(input) == "esc" {
			stack = stack[:1]
			continue
		}

		// Handle based on current mode.
		switch current.mode {
		case "root":
			if input == "0" {
				fmt.Println("Bye!")
				return nil
			}

			if input == "00" {
				if len(folders) == 0 {
					fmt.Println("Tidak ada folder menu lain.")
					waitEnter(reader)
					continue
				}
				stack = append(stack, menuState{mode: "categories", parts: []string{}})
				continue
			}

			cmd := findCommandByInput(commands, input)
			if cmd == nil {
				fmt.Println("Menu tidak valid.")
				waitEnter(reader)
				continue
			}

			if opts.Runner != nil {
				if err := opts.Runner(*cmd); err != nil {
					fmt.Fprintf(os.Stderr, "\nError: %v\n", err)
				}
			}
			waitEnter(reader)

		case "categories":
			if input == "0" {
				stack = stack[:len(stack)-1]
				continue
			}

			folder := findFolderByInput(folders, input)
			if folder == "" {
				fmt.Println("Menu tidak valid.")
				waitEnter(reader)
				continue
			}

			newParts := append(append([]string{}, current.parts...), folder)
			stack = append(stack, menuState{mode: "folder", parts: newParts})

		default: // "folder"
			if input == "0" {
				stack = stack[:len(stack)-1]
				continue
			}

			if input == "00" {
				if len(folders) == 0 {
					fmt.Println("Tidak ada folder menu lain.")
					waitEnter(reader)
					continue
				}
				stack = append(stack, menuState{
					mode:  "categories",
					parts: append([]string{}, current.parts...),
				})
				continue
			}

			cmd := findCommandByInput(commands, input)
			if cmd == nil {
				fmt.Println("Menu tidak valid.")
				waitEnter(reader)
				continue
			}

			if opts.Runner != nil {
				if err := opts.Runner(*cmd); err != nil {
					fmt.Fprintf(os.Stderr, "\nError: %v\n", err)
				}
			}
			waitEnter(reader)
		}
	}
}

// discoverDir reads a directory and returns commands (script files) and
// subfolders that contain commands (recursively checked).
func discoverDir(dirPath string) ([]CommandEntry, []string, error) {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, nil, err
	}

	var commands []CommandEntry
	var folders []string

	for _, entry := range entries {
		fullPath := filepath.Join(dirPath, entry.Name())

		if entry.IsFile() && isScriptFile(entry.Name()) {
			cmd := CommandEntry{
				Key:      strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name())),
				Name:     ToDisplayName(strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))),
				FilePath: fullPath,
			}
			commands = append(commands, cmd)
		}

		if entry.IsDir() && entry.Name() != "node_modules" && entry.Name() != "__pycache__" {
			if DirectoryHasCommands(fullPath) {
				folders = append(folders, entry.Name())
			}
		}
	}

	sort.Slice(commands, func(i, j int) bool {
		return commands[i].Name < commands[j].Name
	})
	sort.Strings(folders)

	return commands, folders, nil
}

// DirectoryHasCommands recursively checks if a directory contains any script files.
// Results are cached for performance (like laravel-js directoryHasCommands).
func DirectoryHasCommands(dirPath string) bool {
	if cached, ok := dirHasCommandsCache[dirPath]; ok {
		return cached
	}

	result := false

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		dirHasCommandsCache[dirPath] = false
		return false
	}

	for _, entry := range entries {
		if entry.IsFile() && isScriptFile(entry.Name()) {
			result = true
			break
		}
		if entry.IsDir() {
			if DirectoryHasCommands(filepath.Join(dirPath, entry.Name())) {
				result = true
				break
			}
		}
	}

	dirHasCommandsCache[dirPath] = result
	return result
}

// DiscoverCommandsRecursive finds all commands in a directory tree.
// Used for the `kopi list` command's awareness of runnable scripts.
func DiscoverCommandsRecursive(dirPath string) []CommandEntry {
	var commands []CommandEntry

	filepath.WalkDir(dirPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && (d.Name() == "node_modules" || d.Name() == "__pycache__") {
			return filepath.SkipDir
		}
		if d.IsFile() && isScriptFile(d.Name()) {
			relPath, _ := filepath.Rel(dirPath, path)
			commands = append(commands, CommandEntry{
				Key:      strings.TrimSuffix(d.Name(), filepath.Ext(d.Name())),
				Name:     ToDisplayName(strings.TrimSuffix(d.Name(), filepath.Ext(d.Name()))),
				FilePath: path,
				Description: strings.ReplaceAll(relPath, "\\", "/"),
			})
		}
		return nil
	})

	return commands
}

// isScriptFile checks if a filename is a runnable script.
func isScriptFile(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".js", ".py", ".sh", ".bat", ".ps1":
		return true
	}
	return false
}

// --- Display functions (migrated from laravel-js app.js) ---

func printRootMenu(commands []CommandEntry, folders []string, parts []string) {
	clearLine()
	fmt.Println("=== MENU ===")
	fmt.Printf("Lokasi: %s\n", FormatBreadcrumb(parts))
	fmt.Println()

	if len(commands) == 0 && len(folders) == 0 {
		fmt.Println("Belum ada command di folder /commands")
		fmt.Println("Buat command pertama dengan: kopi make:cmd <name>")
		fmt.Println("0. Exit")
		return
	}

	for i, cmd := range commands {
		line := fmt.Sprintf("%d. %s", i+1, cmd.Name)
		if cmd.Description != "" {
			line += " - " + cmd.Description
		}
		fmt.Println(line)
	}

	if len(folders) > 0 {
		fmt.Println("00. Buka menu lainnya")
	}

	fmt.Println("0. Exit")
}

func printCategoryMenu(folders []string, parts []string) {
	clearLine()
	fmt.Println("=== MENU KATEGORI ===")
	fmt.Printf("Lokasi: %s\n", FormatBreadcrumb(parts))
	fmt.Println()

	if len(folders) == 0 {
		fmt.Println("Folder ini belum punya subfolder.")
		fmt.Println("0. Back")
		fmt.Println("esc. Kembali ke root")
		return
	}

	for i, folder := range folders {
		fmt.Printf("%d. %s\n", i+1, ToDisplayName(folder))
	}

	fmt.Println()
	fmt.Println("0. Back")
	fmt.Println("esc. Kembali ke root")
}

func printFolderMenu(commands []CommandEntry, folders []string, parts []string) {
	clearLine()
	fmt.Println("=== MENU COMMAND ===")
	fmt.Printf("Lokasi: %s\n", FormatBreadcrumb(parts))
	fmt.Println()

	if len(commands) == 0 {
		fmt.Println("Folder ini belum berisi command.")
	} else {
		for i, cmd := range commands {
			line := fmt.Sprintf("%d. %s", i+1, cmd.Name)
			if cmd.Description != "" {
				line += " - " + cmd.Description
			}
			fmt.Println(line)
		}
	}

	if len(folders) > 0 {
		fmt.Println()
		fmt.Println("00. Buka menu lainnya")
	}

	fmt.Println("0. Back")
	fmt.Println("esc. Kembali ke root")
}

// --- Lookup functions (migrated from laravel-js findCommandByInput/findFolderByInput) ---

func findCommandByInput(commands []CommandEntry, input string) *CommandEntry {
	// Try number selection first.
	if idx, err := strconv.Atoi(input); err == nil {
		idx-- // 1-indexed
		if idx >= 0 && idx < len(commands) {
			return &commands[idx]
		}
		return nil
	}

	// Try name/key match.
	lower := strings.ToLower(input)
	for i := range commands {
		if strings.ToLower(commands[i].Key) == lower ||
			strings.ToLower(commands[i].Name) == lower {
			return &commands[i]
		}
	}
	return nil
}

func findFolderByInput(folders []string, input string) string {
	if idx, err := strconv.Atoi(input); err == nil {
		idx--
		if idx >= 0 && idx < len(folders) {
			return folders[idx]
		}
		return ""
	}

	lower := strings.ToLower(input)
	for _, folder := range folders {
		if strings.ToLower(folder) == lower ||
			strings.ToLower(ToDisplayName(folder)) == lower {
			return folder
		}
	}
	return ""
}

// --- Utility functions ---

// FormatBreadcrumb renders a path like "commands/tools/utils".
func FormatBreadcrumb(parts []string) string {
	if len(parts) == 0 {
		return "commands"
	}
	return "commands/" + strings.Join(parts, "/")
}

// ToDisplayName converts a kebab-case/snake_case filename to Title Case.
// Migrated from laravel-js/core/naming.js toDisplayName.
func ToDisplayName(value string) string {
	// Remove .js/.py extension if present.
	for _, ext := range []string{".js", ".py", ".sh"} {
		value = strings.TrimSuffix(value, ext)
	}

	// Replace separators with spaces.
	value = strings.ReplaceAll(value, "-", " ")
	value = strings.ReplaceAll(value, "_", " ")

	// Insert spaces before uppercase runs (camelCase → camel Case).
	var result strings.Builder
	for i, r := range value {
		if i > 0 && r >= 'A' && r <= 'Z' {
			prev := rune(value[i-1])
			if prev >= 'a' && prev <= 'z' || prev >= '0' && prev <= '9' {
				result.WriteRune(' ')
			}
		}
		result.WriteRune(r)
	}

	// Title-case each word.
	words := strings.Fields(result.String())
	for i, word := range words {
		if len(word) > 0 {
			words[i] = strings.ToUpper(word[:1]) + word[1:]
		}
	}

	return strings.Join(words, " ")
}

func clearLine() {
	// Simple newline separator (cross-platform).
	fmt.Println()
}

func waitEnter(reader *bufio.Reader) {
	fmt.Print("\nTekan Enter untuk lanjut...")
	reader.ReadString('\n')
}
