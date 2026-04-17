package ascii

import(
	"testing"
	"os"
)

func init() {
    os.Chdir("..")
}

func TestReadBannerStandard(t *testing.T) {
	bannerMap, err := ReadBanner("standard")
	if err != nil {
		t.Fatalf("ReadBanner failed: %v", err)
	}
	if len(bannerMap) != 95 {
		t.Errorf("expected 95 characters, got %d", len(bannerMap))
	}
}

func TestReadBannerShadow(t *testing.T) {
	_, err := ReadBanner("shadow")
	if err != nil {
		t.Fatalf("ReadBanner shadow failed: %v", err)
	}
}

func TestReadBannerThinkertoy(t *testing.T) {
	_, err := ReadBanner("thinkertoy")
	if err != nil {
		t.Fatalf("ReadBanner thinkertoy failed: %v", err)
	}
}

func TestReadBannerInvalid(t *testing.T) {
	_, err := ReadBanner("fakebanner")
	if err == nil {
		t.Error("expected error for invalid banner, got nil")
	}
}

func TestGetColorValid(t *testing.T) {
    result := GetColor("red")
    if result == "" {
        t.Error("expected ANSI code for 'red', got empty string")
    }
}

func TestGetColorInvalid(t *testing.T) {
    result := GetColor("purple123")
    if result != "" {
        t.Error("expected empty string for invalid color, got non-empty")
    }
}

func TestRenderWithColorNoSubstring(t *testing.T) {
    bannerMap, _ := ReadBanner("standard")
    output, err := RenderWithColor("Hello", "", "red", bannerMap)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if output == "" {
        t.Error("expected non-empty output, got empty string")
    }
}

func TestRenderWithColorSubstring(t *testing.T) {
	bannerMap, _ := ReadBanner("standard")
	output, err := RenderWithColor("a king kitten have kit", "kit", "red", bannerMap)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output == "" {
		t.Error("expected non-empty output, got empty string")
	}
}

func TestRenderWithColorInvalidColor(t *testing.T) {
	bannerMap, _ := ReadBanner("standard")
	_, err := RenderWithColor("Hello", "", "invalidcolor123", bannerMap)
	if err == nil {
		t.Error("expected error for invalid color, got nil")
	}
}