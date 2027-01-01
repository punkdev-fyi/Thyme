package render

import (
	"testing"

	"github.com/TheScottBot/Thyme/internal/theme"
)

// Specification 4.3: without its glow the widget keeps its look, size and place.
func TestRender_WithoutTheGlowOnlyTheGlowIsGone(t *testing.T) {
	for _, pixelScale := range []float64{0.75, 1, 2} {
		withGlow := renderOrFail(t, newRendererOrFail(t), mockUpText(), pixelScale)
		renderer := newRendererOrFail(t)
		renderer.SetGlowShown(false)
		without := renderOrFail(t, renderer, mockUpText(), pixelScale)

		if without.Width != withGlow.Width || without.Height != withGlow.Height || without.PanelBounds != withGlow.PanelBounds {
			t.Fatalf("scale %v: expected the same size and panel, got %dx%d %v and %dx%d %v", pixelScale,
				without.Width, without.Height, without.PanelBounds, withGlow.Width, withGlow.Height, withGlow.PanelBounds)
		}
		layout := computeLayoutForTest(t, mockUpText(), pixelScale)
		// The outline is centred on the panel's edge, and smoothing adds a pixel.
		outlineReach := theme.OutlineWidth*pixelScale/2 + 1
		for y := 0; y < without.Height; y++ {
			for x := 0; x < without.Width; x++ {
				centreX, centreY := float64(x)+0.5, float64(y)+0.5
				if layout.distanceOutsidePanel(centreX, centreY) > outlineReach && alphaAt(without, x, y) != 0 {
					t.Fatalf("scale %v: pixel (%d, %d) outside the outline has alpha %d", pixelScale, x, y, alphaAt(without, x, y))
				}
				pixelOffset := (y*without.Width + x) * 4
				if layout.isInsidePanelBy(centreX, centreY, 1) &&
					[4]byte(without.Pixels[pixelOffset:pixelOffset+4]) != [4]byte(withGlow.Pixels[pixelOffset:pixelOffset+4]) {
					t.Fatalf("scale %v: pixel (%d, %d) inside the panel changed", pixelScale, x, y)
				}
			}
		}
	}
}

func TestSetGlowShown_TakesEffectOnTheNextFrameAndComesBack(t *testing.T) {
	renderer := newRendererOrFail(t)
	layout := computeLayoutForTest(t, mockUpText(), 1)
	besideThePanel, middleRow := int(layout.panel.Min.X)-3, int(layout.panel.Min.Y+layout.panel.Dy()/2)

	for step, shown := range []bool{true, false, false, true} {
		renderer.SetGlowShown(shown)
		frame := renderOrFail(t, renderer, mockUpText(), 1)
		if drawn := alphaAt(frame, besideThePanel, middleRow) != 0; drawn != shown {
			t.Errorf("step %d: expected the glow shown to be %v, got %v", step, shown, drawn)
		}
	}
	if renderer.staticLayerBuildCount != 3 {
		t.Errorf("expected a rebuild only when the glow changed, got %d builds", renderer.staticLayerBuildCount)
	}
}
