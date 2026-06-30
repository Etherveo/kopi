package platform

import (
	"os"
	"testing"
)

func TestDetectTier_Desktop(t *testing.T) {
	// Clear Termux-related env vars.
	os.Unsetenv("PREFIX")
	os.Unsetenv("ANDROID_ROOT")
	os.Unsetenv("ANDROID_DATA")

	tier := DetectTier()
	if tier != TierDesktop {
		t.Errorf("expected desktop tier, got %q", tier)
	}
}

func TestDetectTier_TermuxPrimary(t *testing.T) {
	// Set the primary Termux signal.
	os.Setenv("PREFIX", "/data/data/com.termux/files/usr")
	defer os.Unsetenv("PREFIX")

	tier := DetectTier()
	if tier != TierMobileTermux {
		t.Errorf("expected mobile-termux tier, got %q", tier)
	}
}

func TestDetectTier_AndroidSecondary(t *testing.T) {
	os.Unsetenv("PREFIX")
	os.Setenv("ANDROID_ROOT", "/system")
	defer os.Unsetenv("ANDROID_ROOT")

	tier := DetectTier()
	if tier != TierMobileTermux {
		t.Errorf("expected mobile-termux tier, got %q", tier)
	}
}

func TestResolveTier_ManualOverride(t *testing.T) {
	// Manual override should always win.
	tier := ResolveTier("desktop")
	if tier != TierDesktop {
		t.Errorf("expected desktop, got %q", tier)
	}

	tier = ResolveTier("mobile-termux")
	if tier != TierMobileTermux {
		t.Errorf("expected mobile-termux, got %q", tier)
	}
}

func TestResolveTier_AutoFallsToDetection(t *testing.T) {
	os.Unsetenv("PREFIX")
	os.Unsetenv("ANDROID_ROOT")
	os.Unsetenv("ANDROID_DATA")

	tier := ResolveTier("auto")
	if tier != TierDesktop {
		t.Errorf("expected desktop on auto (no termux env), got %q", tier)
	}
}

func TestCheckCapability_DesktopAllAllowed(t *testing.T) {
	tags := []CapabilityTag{
		CapBgWatch, CapBgDaemon, CapHeavyProcess,
		CapConcurrentMultiLang, CapLargeArchive,
	}

	for _, tag := range tags {
		decision := CheckCapability(TierDesktop, tag, false)
		if decision != Allowed {
			t.Errorf("expected Allowed for %q on desktop, got %q", tag, decision)
		}
	}
}

func TestCheckCapability_MobileDefaults(t *testing.T) {
	tests := []struct {
		tag      CapabilityTag
		expected Decision
	}{
		{CapBgWatch, Restricted},
		{CapBgDaemon, Blocked},
		{CapHeavyProcess, Warned},
		{CapConcurrentMultiLang, Restricted},
		{CapLargeArchive, Warned},
	}

	for _, tc := range tests {
		decision := CheckCapability(TierMobileTermux, tc.tag, false)
		if decision != tc.expected {
			t.Errorf("expected %q for %q on mobile, got %q", tc.expected, tc.tag, decision)
		}
	}
}

func TestCheckCapability_MobileOverride(t *testing.T) {
	// With override, Restricted/Blocked should become Warned.
	decision := CheckCapability(TierMobileTermux, CapBgDaemon, true)
	if decision != Warned {
		t.Errorf("expected Warned with override for bg-daemon on mobile, got %q", decision)
	}

	decision = CheckCapability(TierMobileTermux, CapBgWatch, true)
	if decision != Warned {
		t.Errorf("expected Warned with override for bg-watch on mobile, got %q", decision)
	}
}

func TestCheckCapability_MobileOverrideNoEffectOnWarned(t *testing.T) {
	// heavy-process is already "warned" — override shouldn't change it.
	decision := CheckCapability(TierMobileTermux, CapHeavyProcess, true)
	if decision != Warned {
		t.Errorf("expected Warned (unchanged) for heavy-process with override, got %q", decision)
	}
}

func TestCheckCapability_UnknownTag(t *testing.T) {
	decision := CheckCapability(TierDesktop, "unknown-tag", false)
	if decision != Allowed {
		t.Errorf("expected Allowed for unknown tag, got %q", decision)
	}
}

func TestDescribeTier(t *testing.T) {
	desc := DescribeTier(TierDesktop)
	if desc == "" {
		t.Error("expected non-empty description for desktop tier")
	}

	desc = DescribeTier(TierMobileTermux)
	if desc != "Mobile (Termux/Android)" {
		t.Errorf("expected 'Mobile (Termux/Android)', got %q", desc)
	}
}
