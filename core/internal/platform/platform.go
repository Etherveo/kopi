// Package platform provides platform tier detection and capability guard.
// ARCHITECTURE.md §10: per-capability matrix with explicit, auditable override.
//
// Phase 0: The mechanism is complete and testable, but nothing meaningful is
// gated yet (no bg-watch/bg-daemon features exist to gate).
package platform

import (
	"fmt"
	"os"
	"runtime"
	"strings"
)

// Tier represents the detected/declared platform context.
type Tier string

const (
	TierDesktop      Tier = "desktop"
	TierMobileTermux Tier = "mobile-termux"
)

// CapabilityTag labels a feature so the guard can evaluate it per tier.
type CapabilityTag string

const (
	CapBgWatch            CapabilityTag = "bg-watch"
	CapBgDaemon           CapabilityTag = "bg-daemon"
	CapHeavyProcess       CapabilityTag = "heavy-process"
	CapConcurrentMultiLang CapabilityTag = "concurrent-multi-lang"
	CapLargeArchive       CapabilityTag = "large-archive"
)

// Decision is the result of a capability check.
type Decision string

const (
	Allowed    Decision = "allowed"
	Warned     Decision = "warned"
	Restricted Decision = "restricted"
	Blocked    Decision = "blocked"
)

// capabilityDefaults defines the default decision for each capability per tier.
// Desktop = everything allowed. Mobile = per the matrix in ARCHITECTURE.md §10.3.
var capabilityDefaults = map[Tier]map[CapabilityTag]Decision{
	TierDesktop: {
		CapBgWatch:             Allowed,
		CapBgDaemon:            Allowed,
		CapHeavyProcess:        Allowed,
		CapConcurrentMultiLang: Allowed,
		CapLargeArchive:        Allowed,
	},
	TierMobileTermux: {
		CapBgWatch:             Restricted,
		CapBgDaemon:            Blocked,
		CapHeavyProcess:        Warned,
		CapConcurrentMultiLang: Restricted,
		CapLargeArchive:        Warned,
	},
}

// DetectTier determines the current platform tier using environment signals.
// Detection order (per ARCHITECTURE.md §10.2):
// 1. Primary: $PREFIX containing "com.termux"
// 2. Secondary: $ANDROID_ROOT / $ANDROID_DATA env vars
// 3. Fallback: desktop
func DetectTier() Tier {
	// Primary signal: Termux sets $PREFIX to /data/data/com.termux/files/usr
	prefix := os.Getenv("PREFIX")
	if strings.Contains(prefix, "com.termux") {
		return TierMobileTermux
	}

	// Secondary signals.
	if os.Getenv("ANDROID_ROOT") != "" || os.Getenv("ANDROID_DATA") != "" {
		return TierMobileTermux
	}

	return TierDesktop
}

// ResolveTier returns the effective tier, honoring config override.
// If configMode is empty or "auto", detection is used.
func ResolveTier(configMode string) Tier {
	switch configMode {
	case "desktop":
		return TierDesktop
	case "mobile-termux":
		return TierMobileTermux
	default:
		// "auto" or empty → detect
		return DetectTier()
	}
}

// CheckCapability evaluates whether a capability is allowed on the given tier.
func CheckCapability(tier Tier, tag CapabilityTag, overrideAllowed bool) Decision {
	defaults, ok := capabilityDefaults[tier]
	if !ok {
		// Unknown tier → allow (fail open for unknown tiers, desktop is the default).
		return Allowed
	}

	decision, ok := defaults[tag]
	if !ok {
		// Unknown capability → allowed by default.
		return Allowed
	}

	// If the decision would restrict/block but the override is set, downgrade
	// to Warned (the one-time risk warning from ARCHITECTURE.md §10.4).
	if overrideAllowed && (decision == Restricted || decision == Blocked) {
		return Warned
	}

	return decision
}

// DescribeTier returns a human-readable description of the current tier.
func DescribeTier(tier Tier) string {
	switch tier {
	case TierDesktop:
		return fmt.Sprintf("Desktop (%s/%s)", runtime.GOOS, runtime.GOARCH)
	case TierMobileTermux:
		return "Mobile (Termux/Android)"
	default:
		return string(tier)
	}
}

// DetectToolchains reports which common toolchains are found in PATH.
// Phase 0: read-only diagnostic only (no auto-install).
func DetectToolchains() map[string]ToolchainInfo {
	toolchains := map[string]string{
		"node":     "node",
		"python":   "python3",
		"php":      "php",
		"go":       "go",
		"git":      "git",
		"composer": "composer",
		"npm":      "npm",
		"pip":      "pip3",
	}

	// On Windows, also check python (without the 3).
	if runtime.GOOS == "windows" {
		toolchains["python"] = "python"
	}

	results := make(map[string]ToolchainInfo)
	for name, binary := range toolchains {
		results[name] = probeToolchain(binary)
	}

	return results
}

// ToolchainInfo holds the detection result for a single toolchain.
type ToolchainInfo struct {
	Binary string
	Found  bool
	Path   string
}

// probeToolchain checks if a binary is available in PATH.
func probeToolchain(binary string) ToolchainInfo {
	info := ToolchainInfo{Binary: binary}

	// Use LookPath equivalent: search PATH.
	pathEnv := os.Getenv("PATH")
	pathSep := ":"
	if runtime.GOOS == "windows" {
		pathSep = ";"
	}

	exts := []string{""}
	if runtime.GOOS == "windows" {
		exts = []string{".exe", ".cmd", ".bat", ""}
	}

	for _, dir := range strings.Split(pathEnv, pathSep) {
		if dir == "" {
			continue
		}
		for _, ext := range exts {
			candidate := fmt.Sprintf("%s%c%s%s", dir, os.PathSeparator, binary, ext)
			if fi, err := os.Stat(candidate); err == nil && !fi.IsDir() {
				info.Found = true
				info.Path = candidate
				return info
			}
		}
	}

	return info
}
