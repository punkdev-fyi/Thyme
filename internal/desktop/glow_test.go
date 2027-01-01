package desktop

import (
	"errors"
	"testing"
)

// glowShown looks beside the panel in the last frame presented.
func (fake *fakePlatform) glowShown() bool {
	return fake.lastGlowAlpha != 0
}

// Specification 4.3.
func TestStart_LeavesOutTheGlowWhenTheSystemAsks(t *testing.T) {
	testCases := []struct {
		name        string
		preferences DisplayPreferences
		glowShown   bool
	}{
		{"neither", DisplayPreferences{}, true},
		{"more contrast", DisplayPreferences{MoreContrast: true}, false},
		{"less transparency", DisplayPreferences{LessTransparency: true}, false},
		{"both", DisplayPreferences{MoreContrast: true, LessTransparency: true}, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			fake := newFakePlatform()
			fake.displayPreferences = testCase.preferences

			startShell(t, fake, "")

			if fake.glowShown() != testCase.glowShown {
				t.Errorf("expected the glow shown to be %v", testCase.glowShown)
			}
		})
	}
}

func TestDisplayPreferencesChanged_TheGlowGoesAndReturnsWithoutMoving(t *testing.T) {
	fixture := startShell(t, newFakePlatform(), "")
	boundsBefore, presentsBefore := fixture.fake.bounds, fixture.fake.presents

	fixture.shell.displayPreferencesChanged()
	if fixture.fake.presents != presentsBefore {
		t.Error("expected no redraw when nothing changed")
	}

	fixture.fake.displayPreferences.LessTransparency = true
	fixture.shell.displayPreferencesChanged()
	if fixture.fake.glowShown() {
		t.Error("expected the glow gone at once")
	}

	fixture.fake.displayPreferences.LessTransparency = false
	fixture.shell.displayPreferencesChanged()
	if !fixture.fake.glowShown() {
		t.Error("expected the glow back")
	}
	if fixture.fake.bounds != boundsBefore {
		t.Errorf("expected the widget to stay at %+v, got %+v", boundsBefore, fixture.fake.bounds)
	}
	if logged := fixture.countLogged(`"msg":"glow changed"`); logged != 2 {
		t.Errorf("expected both changes logged, got %d", logged)
	}
}

func TestDisplayPreferences_UnreadableKeepsTheWidgetAsItIs(t *testing.T) {
	fake := newFakePlatform()
	fake.displayPreferencesError = errors.New("no answer")
	fixture := startShell(t, fake, "")
	if !fake.glowShown() {
		t.Error("expected the glow at start when the settings cannot be read")
	}

	// One setting is known to ask for it, so the other's failure does not matter.
	fake.displayPreferences.MoreContrast = true
	fixture.shell.displayPreferencesChanged()
	if fake.glowShown() {
		t.Error("expected what could be read to be followed")
	}

	fake.displayPreferences.MoreContrast = false
	for range 6 {
		fixture.shell.displayPreferencesChanged()
	}
	if fake.glowShown() {
		t.Error("expected the widget kept as it was while the settings cannot be read")
	}
	// Eight failures in all, logged at 1, 2, 4 and 8.
	if logged := fixture.countLogged("display preferences not read"); logged != 4 {
		t.Errorf("expected the fault logged on doubling, got %d", logged)
	}
}
