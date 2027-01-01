package desktop

import (
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sync/atomic"
	"time"

	"github.com/TheScottBot/Thyme/internal/clockmodel"
	"github.com/TheScottBot/Thyme/internal/eventlog"
	"github.com/TheScottBot/Thyme/internal/placement"
	"github.com/TheScottBot/Thyme/internal/product"
	"github.com/TheScottBot/Thyme/internal/render"
	"github.com/TheScottBot/Thyme/internal/settings"
)

// screenPoint is a place on the desktop, measured from the top left in the
// platform's screen units: physical pixels on Windows, points on macOS.
type screenPoint struct {
	X int32
	Y int32
}

// DisplayPreferences is what the person has asked of every program through the
// system's own settings. Each is true only if it is known to be asked for.
type DisplayPreferences struct {
	MoreContrast     bool
	LessTransparency bool
}

// platform is what the shell asks of the operating system. Every decision
// stays in shell, so it is tested with a fake on every host; an implementation
// only carries each request out. All of it runs on the GUI thread except
// PostTick, which the timer's goroutine calls.
type platform interface {
	// CreateWindow makes the hidden widget window and returns the DPI to draw
	// at. A failure stops Thyme.
	CreateWindow(position screenPoint) (int, error)
	// Show puts the window on screen without taking focus.
	Show()
	// ExeIsTemporary reports whether the exe is somewhere Start at login must
	// not point, because the path will not last.
	ExeIsTemporary() bool

	// Present shows a frame. moveTo nil keeps the window where it is. The
	// frame's pixels are valid only during the call.
	Present(frame render.Frame, moveTo *screenPoint) error
	// InsetsToScreenUnits converts insets in frame pixels to screen units.
	InsetsToScreenUnits(pixels placement.Insets) placement.Insets
	WindowBounds() (placement.Rectangle, error)
	WorkAreas() ([]placement.Rectangle, error)
	MoveWindow(position screenPoint) error
	ApplyLevel(alwaysOnTop bool) error

	// AddTrayIcon shows the icon, or says why it could not.
	AddTrayIcon() error
	RemoveTrayIcon()
	SetAccessibleText(text string) error
	MenuLabels() MenuLabels
	// DisplayPreferences reads the settings afresh. With an error, what could be
	// read is still returned.
	DisplayPreferences() (DisplayPreferences, error)
	// ShowMenu blocks until the menu closes and returns the chosen command, or
	// zero if it was dismissed.
	ShowMenu(entries []MenuEntry, anchor screenPoint) MenuCommand

	StartupEnabled() (bool, error)
	ChangeStartup(change StartupChange) error

	// PostTick asks the GUI thread to call shell.tick.
	PostTick() error
	// TickHousekeeping is the platform's own work on each tick.
	TickHousekeeping()
	// NoticeTimeZoneChange logs, once, that local time is out of date.
	NoticeTimeZoneChange()
	// StartLogFields are extra key and value pairs for the start up log line.
	StartLogFields() []any
	// Close ends the message loop.
	Close()
	// Release frees what the platform holds, after the loop has ended.
	Release()
}

// shell is the one widget's state and every decision about it. Every field is
// read and written on the GUI thread only, except the atomic counter the timer
// goroutine updates.
type shell struct {
	platform platform
	logger   *slog.Logger
	renderer *render.Renderer

	settingsPath     string
	current          settings.Settings
	overwriteAllowed bool
	zones            []clockmodel.Zone

	dpi         int
	panelBounds placement.Insets
	tickTimer   *time.Timer

	trayShown      bool
	exeIsTemporary bool
	lastWindowText string
	glowLeftOut    bool

	// moving is true during a drag, when the widget is the person's to place.
	moving bool
	// boundsAtMoveStart tells a drag from a click that moved nothing. Nil if the
	// window could not be measured, which counts as a drag.
	boundsAtMoveStart *placement.Rectangle
	// closing is true once Exit is chosen, so a last tick adds nothing back.
	closing bool

	lastSaveFailed          bool
	lastStartupChangeFailed bool

	trayFailures         int
	windowTextFailures   int
	presentFailures      int
	renderFailures       int
	rejectedDpiChanges   int
	preferenceFailures   int
	settingsSaveFailures int
	tickPostFailures     atomic.Int64
}

// StartFailureText is what the platform shows when Thyme cannot start, since
// nobody is looking at a log at sign in.
const StartFailureText = "Thyme could not start. The reason is in thyme.log, in the same folder as its settings."

// tickRetryDelay is the pause before a wake the system refused is tried again.
const tickRetryDelay = time.Second

// openLogger logs to the capped file beside the settings. If that cannot be
// opened there is nowhere else a GUI program can report, so logging is
// discarded rather than stopping the clock.
func openLogger(userDataFolder func() (string, error)) (*slog.Logger, func()) {
	folder, folderError := userDataFolder()
	if folderError != nil {
		return slog.New(slog.NewJSONHandler(io.Discard, nil)), func() {}
	}
	logFile, openError := eventlog.OpenRotating(filepath.Join(folder, eventlog.RelativeFilePath()), eventlog.MaximumFileBytes)
	if openError != nil {
		return slog.New(slog.NewJSONHandler(io.Discard, nil)), func() {}
	}
	return slog.New(slog.NewJSONHandler(logFile, nil)), func() { logFile.Close() }
}

// start loads the settings, makes the window and starts the clock. folder is
// the per user folder the settings live under.
func (shell *shell) start(folder string) error {
	shell.settingsPath = filepath.Join(folder, settings.RelativeFilePath())
	loaded, report := settings.Load(shell.settingsPath)
	shell.current, shell.overwriteAllowed = loaded, report.OverwriteAllowed
	for _, rejection := range report.Rejections {
		shell.logger.Warn("settings field rejected", "field", rejection.Field, "reason", string(rejection.Reason))
	}
	shell.loadZones()

	renderer, rendererError := render.NewRenderer()
	if rendererError != nil {
		return rendererError
	}
	shell.renderer = renderer

	startPosition := shell.placeLeft()
	dpi, createError := shell.platform.CreateWindow(startPosition)
	if createError != nil {
		return createError
	}
	shell.dpi = dpi
	shell.reduceScaleToFit()
	shell.exeIsTemporary = shell.platform.ExeIsTemporary()

	shell.followDisplayPreferences()
	shell.redraw(&startPosition)
	shell.placeWhereLeft()
	shell.platform.Show()
	shell.applyLevel()
	if shell.current.ShowInTray {
		shell.addTrayIcon()
	}
	shell.updateWindowText(time.Now())
	returnMemoryToSystem()

	fields := []any{
		"version", product.Version,
		"toolchain", runtime.Version(),
		"architecture", runtime.GOARCH,
		"dpi", shell.dpi,
		"settingsSource", string(report.Source),
		"settingsRejected", len(report.Rejections),
		"zonesShown", len(shell.zones),
		"trayRequested", shell.current.ShowInTray,
		"trayShown", shell.trayShown,
	}
	shell.logger.Info("started", append(fields, shell.platform.StartLogFields()...)...)

	// Assigned before it is aimed, because postTick reads the field.
	shell.tickTimer = time.AfterFunc(time.Hour, shell.postTick)
	shell.aimTimer()
	return nil
}

// loadZones leaves out any zone that does not load and logs why by reason
// and position, never by the label or name the user wrote (datum 0.15).
func (shell *shell) loadZones() {
	shell.zones = shell.zones[:0]
	for zoneIndex, zoneSetting := range shell.current.Zones {
		zone, loadError := clockmodel.LoadZone(zoneSetting.Label, zoneSetting.TimeZone)
		var zoneLoadError *clockmodel.ZoneLoadError
		if errors.As(loadError, &zoneLoadError) {
			shell.logger.Warn("zone not loaded", "position", zoneIndex+1, "reason", string(zoneLoadError.Reason))
			continue
		}
		shell.zones = append(shell.zones, zone)
	}
}

func (shell *shell) stop() {
	if shell.tickTimer != nil {
		shell.tickTimer.Stop()
	}
	shell.removeTrayIcon()
	shell.platform.Release()
}

// postTick runs on the timer's goroutine. It never touches the window, only
// asks the GUI thread to tick. Only a tick re-aims the timer, so a refused post
// must arrange its own next try or the clock would stop.
func (shell *shell) postTick() {
	if postError := shell.platform.PostTick(); postError != nil {
		failureCount := shell.tickPostFailures.Add(1)
		if eventlog.IsWorthLogging(int(failureCount)) {
			shell.logger.Warn("tick could not be posted", "reason", eventlog.ReasonWithoutPath(postError), "count", failureCount)
		}
		shell.tickTimer.Reset(tickRetryDelay)
	}
}

// tick is the GUI thread's half of the timer.
func (shell *shell) tick() {
	if shell.closing {
		return
	}
	now := time.Now()
	shell.redraw(nil)
	shell.aimTimer()
	shell.platform.TickHousekeeping()
	if shell.current.ShowInTray && !shell.trayShown {
		shell.addTrayIcon()
	}
	shell.updateWindowText(now)
}

// aimTimer re-aims from a fresh reading of the wall clock every time, never
// a fixed period, so drift cannot accumulate (specification 3.2). Before the
// timer exists there is nothing to aim: the system can report a clock change
// while Thyme starts, and start aims it at the end.
func (shell *shell) aimTimer() {
	if shell.tickTimer == nil {
		return
	}
	shell.tickTimer.Reset(clockmodel.NextWake(time.Now(), shell.current.ShowSeconds))
}

func (shell *shell) pixelScale() float64 {
	return placement.PixelScale(shell.current.ScalePercent, shell.dpi)
}

func renderTextFrom(snapshot clockmodel.Snapshot) render.Text {
	text := render.Text{Time: snapshot.Time, DateLine: snapshot.DateLine, Zones: make([]render.ZoneLine, len(snapshot.ZoneTimes))}
	for zoneIndex, zoneTime := range snapshot.ZoneTimes {
		text.Zones[zoneIndex] = render.ZoneLine{Label: zoneTime.Label, Time: zoneTime.Time}
	}
	return text
}

// redraw renders now and hands the frame to the window. moveTo nil keeps the
// window where it is.
func (shell *shell) redraw(moveTo *screenPoint) {
	snapshot := clockmodel.TakeSnapshot(time.Now(), time.Local, shell.zones, shell.current.ShowSeconds)
	frame, renderError := shell.renderer.Render(renderTextFrom(snapshot), shell.pixelScale())
	if renderError != nil {
		shell.renderFailures++
		if eventlog.IsWorthLogging(shell.renderFailures) {
			shell.logger.Error("render failed", "reason", eventlog.ReasonWithoutPath(renderError), "count", shell.renderFailures)
		}
		return
	}
	if presentError := shell.platform.Present(frame, moveTo); presentError != nil {
		shell.presentFailures++
		if eventlog.IsWorthLogging(shell.presentFailures) {
			shell.logger.Warn("frame not shown", "reason", eventlog.ReasonWithoutPath(presentError), "count", shell.presentFailures)
		}
		return
	}
	shell.panelBounds = shell.platform.InsetsToScreenUnits(placement.Insets{
		Left: int32(frame.PanelBounds.Min.X), Top: int32(frame.PanelBounds.Min.Y),
		Right: int32(frame.Width - frame.PanelBounds.Max.X), Bottom: int32(frame.Height - frame.PanelBounds.Max.Y),
	})
}

// placeLeft is the place the widget was last left in, brought near enough for
// any platform to use, since the settings file may hold any 32 bit number.
func (shell *shell) placeLeft() screenPoint {
	return screenPoint{X: placement.WithinReach(shell.current.Position.X), Y: placement.WithinReach(shell.current.Position.Y)}
}

// placeWhereLeft puts the widget back in the place it was left in, moved only as
// far as keeps the panel on a display. Working from that place, and not from
// wherever the widget is now, is what returns it when its display comes back.
func (shell *shell) placeWhereLeft() {
	if shell.moving {
		return
	}
	current, rectangleError := shell.platform.WindowBounds()
	if rectangleError != nil {
		shell.logger.Warn("window rectangle unavailable", "reason", eventlog.ReasonWithoutPath(rectangleError))
		return
	}
	left := shell.placeLeft()
	shell.placeOnADisplay(current, placement.Rectangle{
		Left: left.X, Top: left.Y, Right: left.X + current.Width(), Bottom: left.Y + current.Height(),
	})
}

// placeOnADisplay moves the widget to wanted, or as near as keeps the panel on
// the display it belongs to, or the nearest one if that has gone. The decision
// is placement's; this only gathers the rectangles and applies the answer.
func (shell *shell) placeOnADisplay(current placement.Rectangle, wanted placement.Rectangle) {
	workAreas, enumerationError := shell.platform.WorkAreas()
	if enumerationError != nil {
		shell.logger.Warn("monitors not enumerated", "reason", eventlog.ReasonWithoutPath(enumerationError))
		return
	}
	placed, found := placement.Place(wanted, shell.panelBounds, workAreas)
	if !found || placed == current {
		return
	}
	if moveError := shell.platform.MoveWindow(screenPoint{X: placed.Left, Y: placed.Top}); moveError != nil {
		shell.logger.Warn("window not moved on screen", "reason", eventlog.ReasonWithoutPath(moveError))
	}
}

// moveStarted runs when a drag begins. Until moveFinished, nothing else moves the
// widget.
func (shell *shell) moveStarted() {
	shell.moving = true
	shell.boundsAtMoveStart = nil
	if bounds, rectangleError := shell.platform.WindowBounds(); rectangleError == nil {
		shell.boundsAtMoveStart = &bounds
	}
}

// rememberPosition saves where the user left the widget, once per move.
func (shell *shell) rememberPosition() {
	windowBounds, rectangleError := shell.platform.WindowBounds()
	if rectangleError != nil {
		shell.logger.Warn("window rectangle unavailable", "reason", eventlog.ReasonWithoutPath(rectangleError))
		return
	}
	shell.current.Position = settings.Position{X: windowBounds.Left, Y: windowBounds.Top}
	shell.saveSettings("drag")
}

// moveFinished runs when a drag ends. Windows also reports a plain click this
// way, and a click does not change where the widget was left.
func (shell *shell) moveFinished() {
	shell.moving = false
	startedAt := shell.boundsAtMoveStart
	shell.boundsAtMoveStart = nil
	if dropped, rectangleError := shell.platform.WindowBounds(); rectangleError == nil {
		if startedAt != nil && *startedAt == dropped {
			return
		}
		shell.placeOnADisplay(dropped, dropped)
	}
	shell.rememberPosition()
}

// largestScalePercent is the largest step the present display can draw, or zero
// if it can draw none, as when its DPI could not be read.
func (shell *shell) largestScalePercent() int {
	largest := 0
	for _, scalePercent := range settings.ScaleStepsPercent() {
		if render.IsRenderableScale(placement.PixelScale(scalePercent, shell.dpi)) {
			largest = scalePercent
		}
	}
	return largest
}

// reduceScaleToFit replaces a saved step the display cannot draw, which would
// otherwise leave the widget blank.
func (shell *shell) reduceScaleToFit() {
	largest := shell.largestScalePercent()
	if largest == 0 || shell.current.ScalePercent <= largest {
		return
	}
	shell.logger.Warn("scale reduced: the saved step cannot be drawn on this display", "saved", shell.current.ScalePercent, "used", largest, "dpi", shell.dpi)
	shell.current.ScalePercent = largest
}

// saveSettings writes the settings file, a change outside the process, so it
// logs which surface asked (datum 0.14). A file Thyme could not understand is
// never saved over (WE3).
func (shell *shell) saveSettings(origin ActionOrigin) {
	if !shell.overwriteAllowed {
		shell.logger.Info("settings not saved: the file on disk was not understood and is kept", "origin", string(origin))
		return
	}
	saveError := settings.Save(shell.settingsPath, shell.current)
	shell.lastSaveFailed = saveError != nil
	if saveError != nil {
		shell.settingsSaveFailures++
		shell.logger.Warn("settings not saved", "origin", string(origin), "reason", eventlog.ReasonWithoutPath(saveError), "count", shell.settingsSaveFailures)
	}
}

// dpiChanged applies a new DPI. Any program running as the same user can send
// the Windows message this comes from, so a DPI the renderer cannot draw at is
// refused and the last good one kept, rather than leaving the widget frozen on
// failed renders. suggestedPosition is read only once the DPI is accepted, and
// is nil where the platform suggests none.
func (shell *shell) dpiChanged(reportedDpi int, suggestedPosition func() screenPoint) {
	if !render.IsRenderableScale(placement.PixelScale(shell.current.ScalePercent, reportedDpi)) {
		shell.rejectedDpiChanges++
		if eventlog.IsWorthLogging(shell.rejectedDpiChanges) {
			shell.logger.Warn("dpi change refused: the widget cannot be drawn at that scale", "dpi", reportedDpi, "count", shell.rejectedDpiChanges)
		}
		return
	}
	shell.dpi = reportedDpi
	var moveTo *screenPoint
	if suggestedPosition != nil {
		suggested := suggestedPosition()
		moveTo = &suggested
	}
	shell.redraw(moveTo)
	shell.placeWhereLeft()
	returnMemoryToSystem()
	shell.logger.Info("dpi changed", "dpi", shell.dpi)
}

// followDisplayPreferences leaves the glow out while the system asks for more
// contrast or less transparency (specification 4.3), and reports whether that
// changed anything. A setting that cannot be read changes nothing.
func (shell *shell) followDisplayPreferences() bool {
	preferences, readError := shell.platform.DisplayPreferences()
	if readError != nil {
		shell.preferenceFailures++
		if eventlog.IsWorthLogging(shell.preferenceFailures) {
			shell.logger.Warn("display preferences not read", "reason", eventlog.ReasonWithoutPath(readError), "count", shell.preferenceFailures)
		}
	}
	leaveOut := preferences.MoreContrast || preferences.LessTransparency
	if leaveOut == shell.glowLeftOut || (readError != nil && !leaveOut) {
		return false
	}
	shell.glowLeftOut = leaveOut
	shell.renderer.SetGlowShown(!leaveOut)
	shell.logger.Info("glow changed", "shown", !leaveOut, "moreContrast", preferences.MoreContrast, "lessTransparency", preferences.LessTransparency)
	return true
}

// displayPreferencesChanged runs when the system says a setting has changed, which
// may be any setting at all.
func (shell *shell) displayPreferencesChanged() {
	if shell.followDisplayPreferences() {
		shell.redraw(nil)
		returnMemoryToSystem()
	}
}

// clockChanged runs when the wall clock or time zone is changed. Go timers run
// on the monotonic clock and do not see a wall clock jump, so the next wake is
// re-aimed from the new wall time.
func (shell *shell) clockChanged() {
	shell.platform.NoticeTimeZoneChange()
	shell.redraw(nil)
	shell.aimTimer()
}

// resumed runs after sleep.
func (shell *shell) resumed() {
	shell.redraw(nil)
	shell.aimTimer()
}

// applyLevel carries out the always on top setting.
func (shell *shell) applyLevel() {
	if levelError := shell.platform.ApplyLevel(shell.current.AlwaysOnTop); levelError != nil {
		shell.logger.Warn("z order not applied", "reason", eventlog.ReasonWithoutPath(levelError))
	}
}

// addTrayIcon asks for the icon. Each tick asks again while it is wanted and not
// shown, because the system can refuse it when busy, as at sign in.
func (shell *shell) addTrayIcon() {
	addError := shell.platform.AddTrayIcon()
	shell.trayShown = addError == nil
	if addError == nil {
		shell.trayFailures = 0
		return
	}
	shell.trayFailures++
	if eventlog.IsWorthLogging(shell.trayFailures) {
		shell.logger.Warn("tray icon not shown", "reason", eventlog.ReasonWithoutPath(addError), "count", shell.trayFailures)
	}
}

// removeTrayIcon never checks whether the icon was added, so an exit can never
// leave a dead icon behind.
func (shell *shell) removeTrayIcon() {
	shell.platform.RemoveTrayIcon()
	shell.trayShown = false
}

// updateWindowText sets the window's text to the spoken time once a minute,
// so a screen reader reading the window's name has the time to say (WD9).
func (shell *shell) updateWindowText(now time.Time) {
	spoken := product.Name + ": " + clockmodel.SpokenTime(now, time.Local)
	if spoken == shell.lastWindowText {
		return
	}
	if textError := shell.platform.SetAccessibleText(spoken); textError != nil {
		shell.windowTextFailures++
		if eventlog.IsWorthLogging(shell.windowTextFailures) {
			shell.logger.Warn("window text not set", "reason", eventlog.ReasonWithoutPath(textError), "count", shell.windowTextFailures)
		}
		return
	}
	shell.lastWindowText = spoken
}

func (shell *shell) startAtLoginState() (bool, bool) {
	enabled, readError := shell.platform.StartupEnabled()
	if readError != nil {
		shell.logger.Warn("start at login state not read", "reason", eventlog.ReasonWithoutPath(readError))
		return false, true
	}
	return enabled, false
}

// notices are the faults a person choosing from the menu needs to know about,
// for as long as each lasts.
func (shell *shell) notices(labels MenuLabels) []string {
	var notices []string
	if !shell.overwriteAllowed {
		notices = append(notices, labels.FileNotUnderstood)
	}
	if shell.lastSaveFailed {
		notices = append(notices, labels.SaveFailed)
	}
	if shell.lastStartupChangeFailed {
		notices = append(notices, labels.StartAtLoginFailed)
	}
	return notices
}

// showMenu builds the menu fresh, so the start at login tick is read from the
// operating system every time it opens. Opening a menu can raise the widget,
// so the level is reapplied afterwards.
func (shell *shell) showMenu(origin ActionOrigin, anchor screenPoint) {
	startAtLogin, unknown := shell.startAtLoginState()
	labels := shell.platform.MenuLabels()
	entries := BuildMenu(MenuState{
		Labels:                       labels,
		Notices:                      shell.notices(labels),
		LargestScalePercent:          shell.largestScalePercent(),
		Settings:                     shell.current,
		StartAtLogin:                 startAtLogin,
		StartAtLoginUnknown:          unknown,
		StartAtLoginFromTemporaryExe: shell.exeIsTemporary,
	})
	chosen := shell.platform.ShowMenu(entries, anchor)
	shell.applyLevel()
	if chosen != 0 {
		shell.perform(chosen, origin)
	}
}

// perform carries out a menu command. Each logs the command and the surface
// it came from (datum 0.14).
func (shell *shell) perform(command MenuCommand, origin ActionOrigin) {
	if scalePercent, isScale := ScalePercentForCommand(command); isScale {
		shell.changeScale(scalePercent, origin)
		return
	}
	switch command {
	case CommandSeconds:
		shell.current.ShowSeconds = !shell.current.ShowSeconds
		shell.logger.Info("seconds toggled", "showSeconds", shell.current.ShowSeconds, "origin", string(origin))
		shell.redraw(nil)
		shell.placeWhereLeft()
		shell.aimTimer()
		returnMemoryToSystem()
		shell.saveSettings(origin)

	case CommandAlwaysOnTop:
		shell.current.AlwaysOnTop = !shell.current.AlwaysOnTop
		shell.logger.Info("always on top toggled", "alwaysOnTop", shell.current.AlwaysOnTop, "origin", string(origin))
		shell.applyLevel()
		shell.saveSettings(origin)

	case CommandStartAtLogin:
		// A state that cannot be read would be taken for off, and turning it off
		// would turn it on.
		enabled, unknown := shell.startAtLoginState()
		if unknown {
			shell.logger.Warn("start at login not changed: its state could not be read", "origin", string(origin))
			return
		}
		change := StartupChange{Enable: !enabled, Origin: origin}
		if change.Enable && shell.exeIsTemporary {
			shell.logger.Warn("start at login not turned on: this program is not where it will stay", "origin", string(origin))
			return
		}
		changeError := shell.platform.ChangeStartup(change)
		shell.lastStartupChangeFailed = changeError != nil
		if changeError != nil {
			shell.logger.Warn("start at login not changed", "enable", change.Enable, "origin", string(origin), "reason", eventlog.ReasonWithoutPath(changeError))
			return
		}
		if nowEnabled, unknown := shell.startAtLoginState(); unknown || nowEnabled != change.Enable {
			shell.logger.Warn("start at login not yet in effect: the system does not report it", "enable", change.Enable, "origin", string(origin))
			return
		}
		shell.logger.Info("start at login changed", "enable", change.Enable, "origin", string(origin))

	case CommandShowInTray:
		shell.current.ShowInTray = !shell.current.ShowInTray
		shell.logger.Info("tray icon toggled", "showInTray", shell.current.ShowInTray, "origin", string(origin))
		if shell.current.ShowInTray {
			shell.addTrayIcon()
		} else {
			shell.removeTrayIcon()
		}
		shell.saveSettings(origin)

	case CommandExit:
		shell.logger.Info("exit chosen", "origin", string(origin))
		shell.closing = true
		shell.saveSettings(origin)
		shell.removeTrayIcon()
		shell.platform.Close()
	}
}

// changeScale applies a Scale step (WE7). The renderer rebuilds its static
// layer for the new size; the window keeps its top left corner; then it is
// clamped, since a larger widget may now hang off the screen, and saved.
func (shell *shell) changeScale(scalePercent int, origin ActionOrigin) {
	if scalePercent == shell.current.ScalePercent {
		return
	}
	if largest := shell.largestScalePercent(); scalePercent > largest {
		shell.logger.Warn("scale not changed: the widget cannot be drawn at that size on this display", "scalePercent", scalePercent, "largest", largest, "origin", string(origin))
		return
	}
	shell.current.ScalePercent = scalePercent
	shell.logger.Info("scale changed", "scalePercent", scalePercent, "origin", string(origin))
	shell.redraw(nil)
	shell.placeWhereLeft()
	returnMemoryToSystem()
	shell.saveSettings(origin)
}

// returnMemoryToSystem is called after the rare events that rebuild the static
// layer (start, scale, seconds, DPI). A rebuild briefly needs several frames of
// scratch memory that Go would otherwise keep for the life of the process; a
// widget left running all day should hold only what it uses.
func returnMemoryToSystem() {
	debug.FreeOSMemory()
}
