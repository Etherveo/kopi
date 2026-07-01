package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig("my-project")
	if cfg.Name != "my-project" {
		t.Errorf("expected name 'my-project', got %q", cfg.Name)
	}
	if cfg.Version != "0.1.0" {
		t.Errorf("expected version '0.1.0', got %q", cfg.Version)
	}
	if cfg.Core.ScriptsDir != "scripts" {
		t.Errorf("expected scriptsDir 'scripts', got %q", cfg.Core.ScriptsDir)
	}
	if cfg.Platform.Mode != "auto" {
		t.Errorf("expected platform mode 'auto', got %q", cfg.Platform.Mode)
	}
}

func TestSaveAndLoad(t *testing.T) {
	dir := t.TempDir()

	cfg := DefaultConfig("test-project")
	err := Save(dir, &cfg)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Verify file exists.
	if _, err := os.Stat(filepath.Join(dir, "kopi.config.json")); os.IsNotExist(err) {
		t.Fatal("kopi.config.json was not created")
	}

	// Load it back.
	loaded, err := Load(dir)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if loaded.Name != "test-project" {
		t.Errorf("expected name 'test-project', got %q", loaded.Name)
	}
	if loaded.Platform.Mode != "auto" {
		t.Errorf("expected platform mode 'auto', got %q", loaded.Platform.Mode)
	}
}

func TestLoad_MalformedJSON(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "kopi.config.json"), []byte("{invalid json"), 0644)

	_, err := Load(dir)
	if err == nil {
		t.Error("expected error for malformed JSON, got nil")
	}
}

func TestLoad_MissingFile(t *testing.T) {
	dir := t.TempDir()
	_, err := Load(dir)
	if err == nil {
		t.Error("expected error for missing config file, got nil")
	}
}

func TestValidate_MissingName(t *testing.T) {
	cfg := Config{}
	err := cfg.Validate()
	if err == nil {
		t.Error("expected validation error for missing name, got nil")
	}
}

func TestValidate_InvalidPlatformMode(t *testing.T) {
	cfg := Config{Name: "test", Platform: PlatformConfig{Mode: "invalid"}}
	err := cfg.Validate()
	if err == nil {
		t.Error("expected validation error for invalid platform mode, got nil")
	}
}

func TestValidate_ValidModes(t *testing.T) {
	modes := []string{"auto", "desktop", "mobile-termux"}
	for _, mode := range modes {
		cfg := Config{Name: "test", Platform: PlatformConfig{Mode: mode}}
		if err := cfg.Validate(); err != nil {
			t.Errorf("unexpected validation error for mode %q: %v", mode, err)
		}
	}
}

func TestGet_SimpleKey(t *testing.T) {
	cfg := DefaultConfig("test")
	val, err := cfg.Get("name")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != "test" {
		t.Errorf("expected 'test', got %q", val)
	}
}

func TestGet_NestedKey(t *testing.T) {
	cfg := DefaultConfig("test")
	val, err := cfg.Get("platform.mode")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != "auto" {
		t.Errorf("expected 'auto', got %q", val)
	}
}

func TestGet_DeeplyNestedKey(t *testing.T) {
	cfg := DefaultConfig("test")
	val, err := cfg.Get("platform.override.allowMobileUnsafe")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != "false" {
		t.Errorf("expected 'false', got %q", val)
	}
}

func TestGet_NonexistentKey(t *testing.T) {
	cfg := DefaultConfig("test")
	_, err := cfg.Get("nonexistent.key")
	if err == nil {
		t.Error("expected error for nonexistent key, got nil")
	}
}

func TestSet_SimpleValue(t *testing.T) {
	cfg := DefaultConfig("test")
	err := cfg.Set("name", "renamed")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Name != "renamed" {
		t.Errorf("expected 'renamed', got %q", cfg.Name)
	}
}

func TestSet_NestedValue(t *testing.T) {
	cfg := DefaultConfig("test")
	err := cfg.Set("platform.mode", "desktop")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Platform.Mode != "desktop" {
		t.Errorf("expected 'desktop', got %q", cfg.Platform.Mode)
	}
}

func TestSet_BooleanValue(t *testing.T) {
	cfg := DefaultConfig("test")
	err := cfg.Set("platform.override.allowMobileUnsafe", "true")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.Platform.Override.AllowMobileUnsafe {
		t.Error("expected allowMobileUnsafe to be true")
	}
}

func TestSet_PersistsToFile(t *testing.T) {
	dir := t.TempDir()
	cfg := DefaultConfig("test")
	Save(dir, &cfg)

	// Reload, modify, save.
	loaded, _ := Load(dir)
	loaded.Set("platform.mode", "desktop")
	Save(dir, loaded)

	// Reload and verify.
	reloaded, _ := Load(dir)
	if reloaded.Platform.Mode != "desktop" {
		t.Errorf("expected 'desktop' after save, got %q", reloaded.Platform.Mode)
	}
}
