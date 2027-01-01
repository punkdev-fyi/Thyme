package theme

import (
	"image/color"

	"github.com/punkdev-fyi/thyme-theme"
)

// Every size below is in design units: one unit is one pixel at 100 percent
// and 96 DPI. The colours, outline, divider width, corner radius and glow are the
// Thyme theme's, shared with other tools and named here by what the clock uses
// them for. The rest are the clock's own, measured on docs/theme.png, which the
// author decided is a 200 percent render, so a unit is two mock-up pixels. The
// measurements and their uncertainties are in
// docs/evaluation/ACTUAL_CONTRACT_EVALUATION.md (WE4 Plan).

// Colours. The palette is opaque; transparency comes from the renderer's
// coverage, never from here.
var (
	PanelFill = opaqueColour(thyme.PanelFill)

	// TimeText and ZoneTimeText are one colour, the brightest.
	TimeText     = opaqueColour(thyme.PrimaryText)
	ZoneTimeText = TimeText

	// DateText is a step dimmer than the time.
	DateText = opaqueColour(thyme.SecondaryText)

	// ZoneLabelText is the dimmest text, so the eye reads the times first.
	ZoneLabelText = opaqueColour(thyme.DimText)

	// Outline is the bright core of the panel edge.
	Outline = opaqueColour(thyme.OutlineColour)
	Glow    = opaqueColour(thyme.GlowColour)

	// Divider is the vertical rule between the time and the zones.
	Divider = opaqueColour(thyme.DividerColour)
)

// opaqueColour converts the theme's 0xRRGGBB, and is the only place that does.
func opaqueColour(redGreenBlue uint32) color.RGBA {
	return color.RGBA{R: uint8(redGreenBlue >> 16), G: uint8(redGreenBlue >> 8), B: uint8(redGreenBlue), A: 0xff}
}

// Font sizes, in units per em of JetBrains Mono Regular, fitted to the
// mock-up's digit heights and ink widths.
const (
	TimeFontSize = 49.0
	DateFontSize = 18.0
	ZoneFontSize = 17.0
)

// Panel geometry. The panel rectangle is the outline's centre line.
const (
	PanelCornerRadius = thyme.CornerRadius
	OutlineWidth      = thyme.OutlineWidth

	// PaddingLeft runs from the panel edge to the time's and date's pen
	// origin; PaddingRight from the last zone time's advance to the edge.
	PaddingLeft  = 27.0
	PaddingRight = 27.0

	// PaddingVertical runs from the panel edge to the taller of the two
	// blocks; the shorter block is centred against it.
	PaddingVertical = 30.0

	// TimeBaselineToDateBaseline sets the date under the time.
	TimeBaselineToDateBaseline = 34.0

	TimeColumnToDivider = 25.0
	DividerWidth        = thyme.DividerWidth
	DividerToZones      = 26.0

	// DividerInset keeps the divider short of the panel's top and bottom.
	DividerInset = 20.0

	// ZoneLabelToZoneTime is the gap after the label's three advances.
	ZoneLabelToZoneTime = 24.0
	ZoneRowPitch        = 26.5
)

// The glow is the panel's shape blurred by GlowBoxPasses box blurs of
// GlowBoxRadius, which approximates a Gaussian of about 8 units: the fit to
// the mock-up's falloff (+35 red just outside the outline, fading to nothing
// about 20 units out). A box blur spreads exactly its radius per pass, so
// GlowReach is where the glow provably ends and every pixel beyond is fully
// transparent.
const (
	GlowBoxPasses = thyme.GlowPasses
	GlowBoxRadius = thyme.GlowRadius
	GlowReach     = GlowBoxPasses * GlowBoxRadius

	// GlowPeakAlpha scales the blurred shape: about half of it at the panel
	// edge, so roughly 0.2 alpha just outside, as measured.
	GlowPeakAlpha = thyme.GlowStrength
)

// Zone column capacity. The settings package bounds the zone list and the
// label length to the same numbers; the duplication is deliberate (datum 0.7),
// because settings may import nothing but the standard library, and these say
// what the theme has room for while settings says what a file may hold.
const (
	ZoneRowCapacity           = 4
	ZoneLabelColumnCharacters = 3
)
