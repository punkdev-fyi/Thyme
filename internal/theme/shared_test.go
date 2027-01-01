package theme

import (
	"image/color"
	"testing"

	"github.com/punkdev-fyi/thyme-theme"
)

// Each channel differs, so a swapped one cannot pass.
func TestOpaqueColour_ReadsRedGreenBlueFromTheTop(t *testing.T) {
	if converted := opaqueColour(0x123456); converted != (color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}) {
		t.Errorf("expected 12 34 56 opaque, got %+v", converted)
	}
}

// Specification 4: these values are the theme's, and the specification's table
// says what they are. Taking a release that changes one fails here, so a change
// to the look is always a decision.
func TestSharedValues_AreTheThemesAndTheSpecifications(t *testing.T) {
	colours := []struct {
		name      string
		used      color.RGBA
		shared    uint32
		specified uint32
	}{
		{"panel", PanelFill, thyme.PanelFill, 0x12131c},
		{"time", TimeText, thyme.PrimaryText, 0xf894f8},
		{"zone time", ZoneTimeText, thyme.PrimaryText, 0xf894f8},
		{"date", DateText, thyme.SecondaryText, 0xe48be6},
		{"zone label", ZoneLabelText, thyme.DimText, 0xd583d7},
		{"outline", Outline, thyme.OutlineColour, 0xf59ef3},
		{"glow", Glow, thyme.GlowColour, 0xf59ef3},
		{"divider", Divider, thyme.DividerColour, 0xd599d7},
	}
	for _, colour := range colours {
		if colour.shared != colour.specified || colour.used != opaqueColour(colour.specified) {
			t.Errorf("%s: specified %06x, the theme has %06x, used %+v", colour.name, colour.specified, colour.shared, colour.used)
		}
	}

	sizes := []struct {
		name                    string
		used, shared, specified float64
	}{
		{"outline width", OutlineWidth, thyme.OutlineWidth, 1},
		{"divider width", DividerWidth, thyme.DividerWidth, 1},
		{"corner radius", PanelCornerRadius, thyme.CornerRadius, 6.5},
		{"glow passes", GlowBoxPasses, thyme.GlowPasses, 3},
		{"glow radius", GlowBoxRadius, thyme.GlowRadius, 8},
		{"glow strength", GlowPeakAlpha, thyme.GlowStrength, 0.4},
	}
	for _, size := range sizes {
		if size.shared != size.specified || size.used != size.specified {
			t.Errorf("%s: specified %v, the theme has %v, used %v", size.name, size.specified, size.shared, size.used)
		}
	}
}
