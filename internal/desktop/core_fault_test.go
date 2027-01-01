package desktop

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/TheScottBot/Thyme/internal/placement"
	"github.com/TheScottBot/Thyme/internal/settings"
)

func (fixture shellFixture) countLogged(fragment string) int {
	return strings.Count(fixture.log.String(), fragment)
}

func settingsFileWith(position settings.Position, scalePercent int) string {
	return `{"version":1,"position":{"x":` + strconv.Itoa(int(position.X)) + `,"y":` + strconv.Itoa(int(position.Y)) +
		`},"scalePercent":` + strconv.Itoa(scalePercent) + `,"alwaysOnTop":false,"showInTray":true,"showSeconds":true,"zones":[]}`
}

// Specification 3.2.
func TestPostTick_IsTriedAgainAfterTheSystemRefusesIt(t *testing.T) {
	fake := newFakePlatform()
	fixture := startShell(t, fake, "")
	fixture.shell.tickTimer.Stop()
	fake.postsToFail = fake.posts.Load() + 1
	postsBefore := fake.posts.Load()

	fixture.shell.postTick()

	deadline := time.Now().Add(5 * time.Second)
	for fake.posts.Load() < postsBefore+2 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if posts := fake.posts.Load() - postsBefore; posts < 2 {
		t.Errorf("expected another attempt after the failure, got %d in all", posts)
	}
}

// Specification 3.2. Windows delivers messages from other programs while the
// tray icon is added, which is before the clock is running.
func TestStart_SurvivesAClockChangeWhileStarting(t *testing.T) {
	fake := newFakePlatform()
	fake.whileAddingTrayIcon = func() {
		fake.whileAddingTrayIcon = nil
		fake.shell.clockChanged()
		fake.shell.resumed()
	}

	fixture := startShell(t, fake, "")

	if fake.timeZoneNotices != 1 || fixture.shell.tickTimer == nil {
		t.Errorf("expected the change handled and the clock running, got %d notices", fake.timeZoneNotices)
	}
}

// Specification 5.1.
func TestStart_IsSafeFromEveryAcceptedPosition(t *testing.T) {
	const farthestSafe = 1 << 24
	for _, position := range []settings.Position{
		{X: math.MaxInt32, Y: 100}, {X: math.MinInt32, Y: math.MinInt32}, {X: math.MaxInt32, Y: math.MaxInt32}, {X: 100, Y: math.MinInt32},
	} {
		fake := newFakePlatform()
		startShell(t, fake, settingsFileWith(position, 100))

		if created := fake.createdAt; created.X > farthestSafe || created.X < -farthestSafe || created.Y > farthestSafe || created.Y < -farthestSafe {
			t.Errorf("%+v: the window was made at %+v, which a platform may refuse", position, created)
		}
		if bounds := fake.bounds; bounds.Left < 0 || bounds.Top < 0 || bounds.Right > 4000 || bounds.Bottom > 3000 {
			t.Errorf("%+v: expected the widget on the display, got %+v", position, bounds)
		}
	}
}

// Specification 5.1.
func TestDisplays_TheWidgetReturnsWithItsDisplay(t *testing.T) {
	both := []placement.Rectangle{{Left: 0, Top: 0, Right: 1500, Bottom: 950}, {Left: -900, Top: -1440, Right: 2500, Bottom: 0}}
	fake := newFakePlatform()
	fake.workAreas = both
	fixture := startShell(t, fake, settingsFileWith(settings.Position{X: 1587, Y: -1404}, 100))
	left := fake.bounds

	fake.workAreas = both[:1]
	fixture.shell.placeWhereLeft()
	if fake.bounds.Top < 0 || fake.bounds.Right > 1500 {
		t.Fatalf("expected the widget on the display that is left, got %+v", fake.bounds)
	}
	fake.workAreas = both
	fixture.shell.placeWhereLeft()

	if fake.bounds != left {
		t.Errorf("expected the widget back at %+v, got %+v", left, fake.bounds)
	}
}

// Specification 5.1.
func TestDpiChanged_KeepsThePanelOnScreenExceptDuringADrag(t *testing.T) {
	fake := newFakePlatform()
	fixture := startShell(t, fake, "")
	offScreen := func() screenPoint { return screenPoint{X: 3950, Y: 100} }

	fixture.shell.moveStarted()
	fixture.shell.dpiChanged(192, offScreen)
	if fake.bounds.Left != 3950 {
		t.Fatalf("expected a drag left alone, got %+v", fake.bounds)
	}
	fixture.shell.moveFinished()
	fixture.shell.dpiChanged(144, offScreen)

	if fake.bounds.Right > 4000 {
		t.Errorf("expected the widget back on screen, got %+v", fake.bounds)
	}
}

// Specification 4.4: at 450 percent display scaling, 200 percent is 9 pixels
// to a unit and 150 percent is 6.75.
func TestScale_AStepTooLargeForTheDisplayIsNeverUsed(t *testing.T) {
	fake := newFakePlatform()
	fake.dpi = 432
	fixture := startShell(t, fake, settingsFileWith(settings.Position{X: 100, Y: 100}, 200))

	if fake.presents == 0 || fixture.shell.current.ScalePercent != 150 {
		t.Fatalf("expected the widget drawn at 150 percent, got %d frames at %d", fake.presents, fixture.shell.current.ScalePercent)
	}
	fixture.expectLogged(t, "scale reduced")

	fixture.shell.perform(commandScaleFirst+4, OriginWidgetMenu)
	if fixture.shell.current.ScalePercent != 150 {
		t.Errorf("expected 200 percent refused, got %d", fixture.shell.current.ScalePercent)
	}

	fixture.shell.showMenu(OriginWidgetMenu, screenPoint{})
	steps := fake.shownEntries[1].Children
	if !steps[3].Enabled || steps[4].Enabled {
		t.Errorf("expected 150 percent offered and 200 percent greyed, got %+v", steps)
	}
}

// Specification 6 and 10.
func TestTick_TriesTheTrayIconAgainUntilItShows(t *testing.T) {
	fake := newFakePlatform()
	fake.trayWorks = false
	fixture := startShell(t, fake, "")

	for range 7 {
		fixture.shell.tick()
	}
	if fake.trayAdds != 8 {
		t.Errorf("expected a try at start and on each of 7 ticks, got %d", fake.trayAdds)
	}
	if logged := fixture.countLogged("tray icon not shown"); logged != 4 {
		t.Errorf("expected failures 1, 2, 4 and 8 logged, got %d", logged)
	}

	fake.trayWorks = true
	fixture.shell.tick()
	fixture.shell.tick()
	if fake.trayAdds != 9 || !fixture.shell.trayShown {
		t.Errorf("expected no more tries once shown, got %d", fake.trayAdds)
	}
}

func TestTick_LeavesTheTrayIconAloneWhenTurnedOffOrClosing(t *testing.T) {
	fake := newFakePlatform()
	fixture := startShell(t, fake, "")
	fixture.shell.perform(CommandShowInTray, OriginWidgetMenu)
	fixture.shell.tick()
	if fake.trayAdds != 1 {
		t.Errorf("expected an icon turned off to stay off, got %d adds", fake.trayAdds)
	}

	fixture.shell.perform(CommandShowInTray, OriginWidgetMenu)
	fixture.shell.perform(CommandExit, OriginWidgetMenu)
	addsAtExit := fake.trayAdds
	fixture.shell.tick()
	if fake.trayAdds != addsAtExit {
		t.Error("expected no icon added after Exit")
	}
}

// Specification 10.
func TestTick_LogsARepeatedSpokenTimeFaultOnDoubling(t *testing.T) {
	fake := newFakePlatform()
	fake.textError = errors.New("refused")
	fixture := startShell(t, fake, "")

	for range 7 {
		fixture.shell.tick()
	}

	if logged := fixture.countLogged("window text not set"); logged != 4 {
		t.Errorf("expected failures 1, 2, 4 and 8 logged, got %d", logged)
	}
}

// Specification 8.
func TestStartAtLogin_IsNotChangedWhenItsStateCannotBeReadAtTheChoice(t *testing.T) {
	fake := newFakePlatform()
	fake.startupEnabled = true
	fake.startupFailsAfterReads = 1
	fake.chosen = CommandStartAtLogin
	fixture := startShell(t, fake, "")

	fixture.shell.showMenu(OriginWidgetMenu, screenPoint{})

	if len(fake.startupChanges) != 0 {
		t.Errorf("expected nothing changed, got %+v", fake.startupChanges)
	}
}

// Specification 8.
func TestStartAtLogin_IsNotLoggedAsOnWhileAwaitingApproval(t *testing.T) {
	fake := newFakePlatform()
	fake.startupAwaitsApproval = true
	fixture := startShell(t, fake, "")

	fixture.shell.perform(CommandStartAtLogin, OriginWidgetMenu)

	if fixture.countLogged("start at login changed") != 0 {
		t.Error("expected no claim that it changed")
	}
	fixture.expectLogged(t, "start at login not yet in effect")
}

func (fixture shellFixture) noticeLabels() []string {
	fixture.fake.chosen = 0
	fixture.shell.showMenu(OriginWidgetMenu, screenPoint{})
	var labels []string
	for _, entry := range fixture.fake.shownEntries {
		if entry.Kind != MenuItem || entry.Command != 0 {
			break
		}
		labels = append(labels, entry.Label)
	}
	return labels
}

// Specification 7.
func TestMenu_SaysWhenSettingsAreNotSaved(t *testing.T) {
	healthy := startShell(t, newFakePlatform(), "")
	if labels := healthy.noticeLabels(); len(labels) != 0 {
		t.Errorf("expected no notice without a fault, got %v", labels)
	}

	broken := startShell(t, newFakePlatform(), `{"version": 99}`)
	if labels := broken.noticeLabels(); len(labels) != 1 || labels[0] != macMenuLabels.FileNotUnderstood {
		t.Errorf("expected the file notice, got %v", labels)
	}

	// A file where the settings folder should be makes every save fail.
	failing := startShell(t, newFakePlatform(), "")
	goodPath := failing.shell.settingsPath
	blocker := filepath.Join(failing.folder, "blocker")
	if writeError := os.WriteFile(blocker, nil, 0o644); writeError != nil {
		t.Fatal(writeError)
	}
	failing.shell.settingsPath = filepath.Join(blocker, "settings.json")
	failing.shell.perform(CommandSeconds, OriginWidgetMenu)
	if labels := failing.noticeLabels(); len(labels) != 1 || labels[0] != macMenuLabels.SaveFailed {
		t.Errorf("expected the save notice, got %v", labels)
	}
	failing.shell.settingsPath = goodPath
	failing.shell.perform(CommandSeconds, OriginWidgetMenu)
	if labels := failing.noticeLabels(); len(labels) != 0 {
		t.Errorf("expected the notice gone after a good save, got %v", labels)
	}
}

// Specification 7.
func TestMenu_SaysWhenStartAtLoginCouldNotBeChanged(t *testing.T) {
	fake := newFakePlatform()
	fake.startupChangeError = errors.New("refused")
	fixture := startShell(t, fake, "")

	fixture.shell.perform(CommandStartAtLogin, OriginWidgetMenu)
	if labels := fixture.noticeLabels(); len(labels) != 1 || labels[0] != macMenuLabels.StartAtLoginFailed {
		t.Errorf("expected the notice, got %v", labels)
	}

	fake.startupChangeError = nil
	fixture.shell.perform(CommandStartAtLogin, OriginWidgetMenu)
	if labels := fixture.noticeLabels(); len(labels) != 0 {
		t.Errorf("expected the notice gone once it works, got %v", labels)
	}
}

// Specification 5.1. Windows reports a plain click as a drag that went nowhere,
// which must not make a widget pushed off its own display forget it.
func TestMoveFinished_AClickDoesNotChangeThePlaceLeft(t *testing.T) {
	fake := newFakePlatform()
	fake.workAreas = []placement.Rectangle{{Left: 0, Top: 0, Right: 1500, Bottom: 950}}
	left := settings.Position{X: 1587, Y: -1404}
	fixture := startShell(t, fake, settingsFileWith(left, 100))

	fixture.shell.moveStarted()
	fixture.shell.moveFinished()

	if fixture.shell.current.Position != left || fixture.savedSettings(t).Position != left {
		t.Errorf("expected the place left kept, got %+v", fixture.shell.current.Position)
	}
}
