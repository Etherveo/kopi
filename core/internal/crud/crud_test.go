package crud

import (
	"os"
	"path/filepath"
	"testing"
)

// --- SafeResolve Tests ---

func TestSafeResolve_ValidRelativePath(t *testing.T) {
	root := t.TempDir()
	result, err := SafeResolve(root, "scripts/hello.js")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := filepath.Join(root, "scripts", "hello.js")
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestSafeResolve_DotPath(t *testing.T) {
	root := t.TempDir()
	result, err := SafeResolve(root, ".")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	absRoot, _ := filepath.Abs(root)
	if result != absRoot {
		t.Errorf("expected %q, got %q", absRoot, result)
	}
}

func TestSafeResolve_TraversalBlocked(t *testing.T) {
	root := t.TempDir()

	tests := []string{
		"../../etc/passwd",
		"../../../",
		"scripts/../../..",
		"scripts/../../../secret",
		"../outside-file.txt",
	}

	for _, path := range tests {
		_, err := SafeResolve(root, path)
		if err == nil {
			t.Errorf("expected traversal error for path %q, got nil", path)
		}
	}
}

func TestSafeResolve_AbsolutePathOutside(t *testing.T) {
	root := t.TempDir()

	// On Windows, paths without a drive letter (like /etc/passwd) are not
	// truly absolute — filepath.IsAbs returns false and they get joined as
	// relative paths. Use a proper absolute path for the current OS.
	var outsidePath string
	if os.PathSeparator == '\\' {
		// Windows: use a drive-letter absolute path clearly outside the temp dir.
		outsidePath = "C:\\Windows\\System32\\cmd.exe"
	} else {
		outsidePath = "/etc/passwd"
	}

	_, err := SafeResolve(root, outsidePath)
	if err == nil {
		t.Errorf("expected error for absolute path %q outside project, got nil", outsidePath)
	}
}

func TestSafeResolve_EmptyRoot(t *testing.T) {
	_, err := SafeResolve("", "test.txt")
	if err == nil {
		t.Error("expected error for empty project root, got nil")
	}
}

func TestSafeResolve_NestedValidPath(t *testing.T) {
	root := t.TempDir()
	result, err := SafeResolve(root, "a/b/c/d/e/file.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := filepath.Join(root, "a", "b", "c", "d", "e", "file.txt")
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

// --- CreateFile Tests ---

func TestCreateFile_NewFile(t *testing.T) {
	root := t.TempDir()
	// Create a minimal config so FindProjectRoot isn't needed here.
	err := CreateFile(root, "test.txt", "hello world", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(root, "test.txt"))
	if err != nil {
		t.Fatalf("cannot read created file: %v", err)
	}
	if string(content) != "hello world" {
		t.Errorf("expected 'hello world', got %q", string(content))
	}
}

func TestCreateFile_RefusesOverwrite(t *testing.T) {
	root := t.TempDir()
	// Create the file first.
	os.WriteFile(filepath.Join(root, "existing.txt"), []byte("old"), 0644)

	err := CreateFile(root, "existing.txt", "new", false)
	if err == nil {
		t.Error("expected error when overwriting without force, got nil")
	}
}

func TestCreateFile_ForcedOverwrite(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "existing.txt"), []byte("old"), 0644)

	err := CreateFile(root, "existing.txt", "new", true)
	if err != nil {
		t.Fatalf("unexpected error with force: %v", err)
	}

	content, _ := os.ReadFile(filepath.Join(root, "existing.txt"))
	if string(content) != "new" {
		t.Errorf("expected 'new', got %q", string(content))
	}
}

func TestCreateFile_CreatesParentDirs(t *testing.T) {
	root := t.TempDir()
	err := CreateFile(root, "a/b/c/deep.txt", "deep", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := os.Stat(filepath.Join(root, "a", "b", "c", "deep.txt")); os.IsNotExist(err) {
		t.Error("file with deep parents was not created")
	}
}

func TestCreateFile_TraversalBlocked(t *testing.T) {
	root := t.TempDir()
	err := CreateFile(root, "../../evil.txt", "hack", false)
	if err == nil {
		t.Error("expected traversal error, got nil")
	}
}

// --- CreateDir Tests ---

func TestCreateDir_Simple(t *testing.T) {
	root := t.TempDir()
	err := CreateDir(root, "mydir")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	info, err := os.Stat(filepath.Join(root, "mydir"))
	if err != nil || !info.IsDir() {
		t.Error("directory was not created")
	}
}

func TestCreateDir_Nested(t *testing.T) {
	root := t.TempDir()
	err := CreateDir(root, "a/b/c/d")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	info, err := os.Stat(filepath.Join(root, "a", "b", "c", "d"))
	if err != nil || !info.IsDir() {
		t.Error("nested directory was not created")
	}
}

func TestCreateDir_TraversalBlocked(t *testing.T) {
	root := t.TempDir()
	err := CreateDir(root, "../../outside")
	if err == nil {
		t.Error("expected traversal error, got nil")
	}
}

// --- RemoveFile Tests ---

func TestRemoveFile_Success(t *testing.T) {
	root := t.TempDir()
	filePath := filepath.Join(root, "removeme.txt")
	os.WriteFile(filePath, []byte("bye"), 0644)

	err := RemoveFile(root, "removeme.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := os.Stat(filePath); !os.IsNotExist(err) {
		t.Error("file was not removed")
	}
}

func TestRemoveFile_PrunesEmptyParents(t *testing.T) {
	root := t.TempDir()
	// Create nested structure.
	deepDir := filepath.Join(root, "a", "b", "c")
	os.MkdirAll(deepDir, 0755)
	filePath := filepath.Join(deepDir, "file.txt")
	os.WriteFile(filePath, []byte("content"), 0644)

	err := RemoveFile(root, "a/b/c/file.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// All empty parents should be pruned.
	if _, err := os.Stat(filepath.Join(root, "a")); !os.IsNotExist(err) {
		t.Error("empty parent 'a' was not pruned")
	}
}

func TestRemoveFile_PreservesNonEmptyParents(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "a", "b"), 0755)
	os.WriteFile(filepath.Join(root, "a", "b", "file1.txt"), []byte("1"), 0644)
	os.WriteFile(filepath.Join(root, "a", "b", "file2.txt"), []byte("2"), 0644)

	err := RemoveFile(root, "a/b/file1.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Parent should still exist because file2.txt is there.
	if _, err := os.Stat(filepath.Join(root, "a", "b")); os.IsNotExist(err) {
		t.Error("non-empty parent was incorrectly pruned")
	}
}

func TestRemoveFile_CannotRemoveRoot(t *testing.T) {
	root := t.TempDir()
	err := RemoveFile(root, ".")
	if err == nil {
		t.Error("expected error when removing project root, got nil")
	}
}

func TestRemoveFile_TraversalBlocked(t *testing.T) {
	root := t.TempDir()
	err := RemoveFile(root, "../../outside.txt")
	if err == nil {
		t.Error("expected traversal error, got nil")
	}
}

// --- CleanDir Tests ---

func TestCleanDir_RemovesFiles(t *testing.T) {
	root := t.TempDir()
	targetDir := filepath.Join(root, "target")
	os.MkdirAll(targetDir, 0755)
	os.WriteFile(filepath.Join(targetDir, "a.txt"), []byte("a"), 0644)
	os.WriteFile(filepath.Join(targetDir, "b.txt"), []byte("b"), 0644)

	err := CleanDir(root, "target", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	entries, _ := os.ReadDir(targetDir)
	if len(entries) != 0 {
		t.Errorf("expected empty directory, got %d entries", len(entries))
	}
}

func TestCleanDir_KeepsSubdirsWithoutRecursive(t *testing.T) {
	root := t.TempDir()
	targetDir := filepath.Join(root, "target")
	os.MkdirAll(filepath.Join(targetDir, "subdir"), 0755)
	os.WriteFile(filepath.Join(targetDir, "file.txt"), []byte("data"), 0644)

	err := CleanDir(root, "target", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	entries, _ := os.ReadDir(targetDir)
	// Only the subdir should remain.
	if len(entries) != 1 || !entries[0].IsDir() {
		t.Errorf("expected only subdir to remain, got %d entries", len(entries))
	}
}

func TestCleanDir_RecursiveRemovesAll(t *testing.T) {
	root := t.TempDir()
	targetDir := filepath.Join(root, "target")
	os.MkdirAll(filepath.Join(targetDir, "sub", "deep"), 0755)
	os.WriteFile(filepath.Join(targetDir, "file.txt"), []byte("data"), 0644)
	os.WriteFile(filepath.Join(targetDir, "sub", "deep", "inner.txt"), []byte("inner"), 0644)

	err := CleanDir(root, "target", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	entries, _ := os.ReadDir(targetDir)
	if len(entries) != 0 {
		t.Errorf("expected empty directory after recursive clean, got %d entries", len(entries))
	}
}

func TestCleanDir_TraversalBlocked(t *testing.T) {
	root := t.TempDir()
	err := CleanDir(root, "../../", true)
	if err == nil {
		t.Error("expected traversal error, got nil")
	}
}

func TestCleanDir_NotADirectory(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "file.txt"), []byte("data"), 0644)

	err := CleanDir(root, "file.txt", false)
	if err == nil {
		t.Error("expected error for non-directory, got nil")
	}
}

// --- ListRecursive Tests ---

func TestListRecursive_FindsNestedFiles(t *testing.T) {
	root := t.TempDir()

	// Create a nested structure — this is the regression test for the
	// laravel-py bug where pkgutil.iter_modules only saw top-level commands.
	os.MkdirAll(filepath.Join(root, "commands", "tools"), 0755)
	os.MkdirAll(filepath.Join(root, "commands", "utils", "deep"), 0755)
	os.WriteFile(filepath.Join(root, "commands", "hello.js"), []byte(""), 0644)
	os.WriteFile(filepath.Join(root, "commands", "tools", "archiver.js"), []byte(""), 0644)
	os.WriteFile(filepath.Join(root, "commands", "utils", "deep", "nested.py"), []byte(""), 0644)

	entries, err := ListRecursive(root, "commands")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should find: tools/, utils/, utils/deep/, hello.js, tools/archiver.js, utils/deep/nested.py
	if len(entries) != 6 {
		t.Errorf("expected 6 entries, got %d", len(entries))
		for _, e := range entries {
			t.Logf("  %s (dir=%v)", e.Path, e.IsDir)
		}
	}

	// Verify the deeply nested file is found.
	found := false
	for _, e := range entries {
		if e.Path == "utils/deep/nested.py" {
			found = true
			break
		}
	}
	if !found {
		t.Error("deeply nested file utils/deep/nested.py was not found — regression!")
	}
}

func TestListRecursive_EmptyDir(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "empty"), 0755)

	entries, err := ListRecursive(root, "empty")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("expected 0 entries for empty dir, got %d", len(entries))
	}
}

func TestListRecursive_TraversalBlocked(t *testing.T) {
	root := t.TempDir()
	_, err := ListRecursive(root, "../../")
	if err == nil {
		t.Error("expected traversal error, got nil")
	}
}

// --- FindProjectRoot Tests ---

func TestFindProjectRoot_Found(t *testing.T) {
	root := t.TempDir()
	// Create a kopi.config.json.
	os.WriteFile(filepath.Join(root, "kopi.config.json"), []byte(`{"name":"test"}`), 0644)

	// Search from a subdirectory.
	subDir := filepath.Join(root, "a", "b")
	os.MkdirAll(subDir, 0755)

	found, err := FindProjectRoot(subDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	absRoot, _ := filepath.Abs(root)
	if found != absRoot {
		t.Errorf("expected %q, got %q", absRoot, found)
	}
}

func TestFindProjectRoot_NotFound(t *testing.T) {
	// Use a temp dir with no config.
	dir := t.TempDir()
	_, err := FindProjectRoot(dir)
	if err == nil {
		t.Error("expected error when no kopi.config.json exists, got nil")
	}
}

// --- Template Tests ---

func TestRenderTemplate_NameSubstitution(t *testing.T) {
	tmpl := Template{Content: "Hello {{NAME}}!"}
	result := RenderTemplate(tmpl, "scripts/my-script.js")
	if result != "Hello my-script!" {
		t.Errorf("expected 'Hello my-script!', got %q", result)
	}
}

func TestGetFileTemplate_KnownExtension(t *testing.T) {
	tmpl := GetFileTemplate("test.js")
	if tmpl.Extension != ".js" {
		t.Errorf("expected .js template, got %q", tmpl.Extension)
	}
	if tmpl.Content == "" {
		t.Error("expected non-empty template content for .js")
	}
}

func TestGetFileTemplate_UnknownExtension(t *testing.T) {
	tmpl := GetFileTemplate("test.xyz")
	if tmpl.Content != "" {
		t.Error("expected empty template for unknown extension")
	}
}

func TestGetScriptTemplate_JS(t *testing.T) {
	tmpl, ok := GetScriptTemplate("js")
	if !ok {
		t.Fatal("expected js script template to exist")
	}
	if tmpl.Extension != ".js" {
		t.Errorf("expected .js extension, got %q", tmpl.Extension)
	}
}

func TestGetScriptTemplate_Py(t *testing.T) {
	tmpl, ok := GetScriptTemplate("py")
	if !ok {
		t.Fatal("expected py script template to exist")
	}
	if tmpl.Extension != ".py" {
		t.Errorf("expected .py extension, got %q", tmpl.Extension)
	}
}

func TestGetScriptTemplate_Unknown(t *testing.T) {
	_, ok := GetScriptTemplate("rust")
	if ok {
		t.Error("expected rust script template to not exist")
	}
}
