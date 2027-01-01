# Thyme: specification

Version 5, dated 1 January 2027. This is the contract of what Thyme is. Where
the software does something else, the software has a bug.

Section 14 lists every change to this contract. A later change is added there
and to the section it alters, or as a new file beside this one in `docs/`. All
of them are read together as one specification. Where two parts disagree, the one
with the later change in section 14 wins, and the older one is a mistake to
correct.

## Applying the datum

- **Datum:** engineering datum version 3.1, 1 January 2027. Version 1 of this
  specification applied version 2 of the datum.
- **Optional modules:** none. Module B does not apply because this is one
  product. Module A does not apply because Thyme is written in a memory safe
  language. The one exception is the thin layer that talks to the macOS window
  system, which parses no input from outside the program.
- **Beyond the datum:** the clean room rule in section 2, the offline rule in
  section 11 and the budgets in section 12.
- **Identifiers:** `WD` is a decision, `WE` a phase of the original build and
  `WU` a value that was unknown until measured.
- **Departures:** `IMPLEMENTATION_DEVIATIONS.md`.

### Where this document came from

Version 1, of 13 October 2026, was written before the repository and was never
added to it. No copy was found on 1 January 2027. This version is therefore
written from what the software does, as the datum requires in that case. Its
sources are the code and tests at commit `7e29284`, and the records in
`docs/evaluation/ACTUAL_CONTRACT_EVALUATION.md`, `TESTING.md`,
`HARDWARE_COMPATIBILITY.md` and `IMPLEMENTATION_DEVIATIONS.md`. It is not a copy
of version 1 and quotes nothing from it.

What was found wrong on the way is recorded in the evaluation record under
1 January 2027, not written in here as intended.

Comments and records from before this version cite version 1 by its own
numbering. This is where each of those now lives:

| Version 1 | Here |
|---|---|
| Part 1, behaviour | sections 3 to 9 |
| Part 1.2, standard menus | section 7 |
| Part 2, packages | the layout table in `docs/BUILDING.md` |
| 2.2, the tick | section 3.2 |
| Part 5, the log | section 10 |
| Part 6, offline | section 11 |
| WE1 to WE8, build phases | the evaluation record; their behaviour is in sections 3 to 12 |

## 1. Purpose

Thyme is a very small desktop clock for Windows and macOS. It shows the local
time, the date and up to four world clocks on a borderless panel that sits on
the desktop and can be dragged anywhere.

- **MUST** show the right time at a glance, without a click.
- **MUST NOT** take keyboard focus from what the user is doing.
- **MUST** have one window, one theme and one menu, with no settings window.

### 1.1 Platforms

| Platform | Versions | Processors | Decision |
|---|---|---|---|
| Windows | Windows 10 version 1703 or later, Windows 11 | amd64 and arm64 | WD10 |
| macOS | 13 or later | arm64 | WD11 |

The Windows floor is the first release with the display scaling support Thyme
needs. The macOS floor is the first release with the login item service that
Open at Login uses.

Everything here holds on both platforms unless it names one.

## 2. Name, origin and licence

- The name is Thyme (WD2).
- The licence is MIT, held by TheScottBot (WD1).
- Thyme reproduces behaviour observed in DeskTick and is a clean room
  reimplementation. **MUST NOT** read DeskTick's source, or use its code, name,
  icons or images (WD1). Thyme is not affiliated with DeskTick.
- The typeface is JetBrains Mono Regular, carried inside the program, so the
  widget looks the same whatever fonts are installed (WD4). Its own licence is
  kept beside it.

## 3. The clock

### 3.1 What it shows

| Element | Form | Example |
|---|---|---|
| Time, seconds on | 24 hour, `HH:MM:SS` | `21:04:09` |
| Time, seconds off | 24 hour, `HH:MM` | `21:04` |
| Date line | three letter weekday in lower case, a space, the ISO date | `tue 2026-10-13` |
| World clock | its label, then 24 hour `HH:MM` | `LDN 20:04` |

- The time and date are in the system's local zone.
- There are zero to four world clocks, in the order of the settings file. They
  never show seconds.
- Each zone follows its own daylight saving changes.
- World clock zones **MUST** load on a machine with no time zone data of its own.
- **MUST NOT** substitute another zone for one that cannot be loaded, since a
  plausible wrong time is worse than none. An empty name, `Local` or an unknown
  name is refused. That world clock is left out, the others are still shown, and
  the log records its position in the list and the reason.
- All words are English (WD7).

### 3.2 Keeping time

- With seconds on, the widget redraws once a second. With seconds off, it
  redraws once a minute (WD8).
- Each wake is aimed 20 milliseconds after the next whole second or minute of
  the wall clock. Waking exactly on the boundary risks reading the old second
  and then skipping one.
- **MUST** re-aim from a fresh reading of the wall clock after every redraw, so
  drift never builds up.
- **MUST** redraw at once and re-aim after the computer wakes from sleep, and
  after the system clock or time zone is changed, including while Thyme is still
  starting.
- A wake that the system refuses to deliver is tried again one second later, so
  one failure never stops the clock.
- The clock keeps moving while the menu is open. On macOS it also keeps moving
  during a drag, and is not slowed by the system's power saving for background
  apps. It does not stop the computer sleeping.

## 4. The look

`docs/theme.png` is the design, drawn at 200 percent. Sizes here are in design
units. One unit is one pixel at 100 percent scale on a 96 DPI display, and one
point on macOS.

The look is shared with the other punkdev tools. Its colours, outline width,
divider width, corner radius and glow are those of the
[Thyme theme](https://github.com/punkdev-fyi/thyme-theme), release v1.1.0, which is
their source. The release is named because the theme asks each tool to say which
one it uses, and a later one could change how Thyme looks. Taking a later one is a
change to this specification. The font sizes and the clock's layout are Thyme's own.

### 4.1 Colours

Each value is the theme's, under the name beside it, and is given here so that this
document can be read alone.

| Element | Colour | Theme's name |
|---|---|---|
| Panel | `#12131C` | `panel_fill` |
| Time and world clock times | `#F894F8` | `primary_text` |
| Date line | `#E48BE6` | `secondary_text` |
| World clock labels | `#D583D7` | `dim_text` |
| Panel outline | `#F59EF3` | `outline_colour` |
| Glow | `#F59EF3` | `glow_colour` |
| Divider | `#D599D7` | `divider_colour` |

- Inside its outline the panel is fully opaque, so the text reads the same over
  any wallpaper.
- Every text colour **MUST** have a contrast of at least 4.5 to 1 against the
  panel, at every scale.

### 4.2 Sizes

The corner radius, outline width and divider width are the theme's. The rest are
Thyme's own.

| Element | Units |
|---|---|
| Time text | 49 |
| Date text | 18 |
| World clock text | 17 |
| Panel corner radius | 6.5 |
| Outline width | 1 |
| Padding, left and right | 27 |
| Padding, top and bottom, to the taller block | 30 |
| Time baseline to date baseline | 34 |
| Time column to divider | 25 |
| Divider width | 1 |
| Divider inset from the panel's top and bottom | 20 |
| Divider to world clock labels | 26 |
| World clock label column | 3 characters |
| Label column to its time | 24 |
| World clock row pitch | 26.5 |

### 4.3 Arrangement

- The time is on the left with the date under it. The divider comes next, then
  the world clocks, one to a row with labels and times in two columns.
- The shorter of the two blocks is centred against the taller.
- The panel is as wide and tall as what it holds. With no world clocks, the
  divider and the right hand column are gone. With seconds off, the panel
  narrows to the wider of the time and the date.
- The divider is always at least one whole pixel wide, so it stays crisp.
- A soft, even glow in the outline's colour surrounds the panel and ends within
  24 units of it. Its strength is about 0.2 just outside the outline. It is the
  theme's glow: the panel's shape blurred by three box blurs of radius 8, at 0.4
  strength.
- The glow **MUST** be left out while the system asks for more contrast or less
  transparency, as the theme requires:

  | System | More contrast | Less transparency |
  |---|---|---|
  | Windows | a contrast theme is on | Transparency effects is off |
  | macOS | Increase contrast is on | Reduce transparency is on |

  Nothing else changes: the panel keeps its look, its size and its place. This is
  read at start, and again whenever the system says a setting has changed, so the
  glow goes and returns without a restart. If a setting cannot be read, that is
  logged and the widget stays as it is, with the glow at start.
- Everything beyond the glow is fully transparent. There is no window frame,
  title bar or system shadow.
- Nothing is animated apart from the changing digits.

### 4.4 Scale

- The steps are 75, 100, 125, 150 and 200 percent (WD5). No other scale is
  accepted.
- All sizes change in proportion, and text is drawn afresh at each size rather
  than stretched.
- The widget is drawn at the resolution of the display it is on. It is redrawn
  when it moves to a display of another resolution, or when the display's
  scaling changes.
- Scale and display scaling combined may be at most 8 pixels to a unit. A scale
  step that would pass that limit on the present display is greyed out in the
  menu and cannot be chosen. At start, a saved step that would pass it is replaced
  by the largest that does not, and that is logged.
- A display change that would pass the limit is refused and logged, and the last
  good size is kept. On Windows any program of the same user can send such a
  change, so it is treated as untrusted input.

## 5. The window

- **MUST NOT** take focus when shown, clicked or dragged.
- It has no taskbar button and no Dock icon, and is not in the window switcher.
- It can be dragged from anywhere on the panel. The glow takes clicks wherever
  it is drawn. Clicks beyond it, or where it has been left out, reach whatever is
  behind.
- Only one Thyme runs at a time for a signed in user. A second one exits at
  once, without an error, and logs that it did.

### 5.1 Position

- It opens where it was last left. The position is saved once, when a drag ends.
  Only a drag changes the place the widget is left in.
- Whenever the widget is placed, it goes to the place it was left in, moved only as
  far as the rules below need. So when a display goes away the widget moves to
  another, and when that display comes back the widget returns to where it was.
- The position is the window's top left corner, which includes the transparent
  margin around the glow. On Windows it is in physical pixels of the virtual
  screen. On macOS it is in points from the top left of the main display. It may
  be negative.
- **MUST** keep the whole panel inside the work area of a display, which leaves
  out the taskbar, the menu bar and the Dock. This is applied at start, after a
  drag, after a change of scale or of seconds, and when displays or their scaling
  change. It is not applied in the middle of a drag.
- Every position the settings file accepts **MUST** be safe to start from, however
  far it is from any display.
- The display used is the one the widget overlaps most, or else the nearest.
- The glow may hang off the screen.
- If the panel is larger than the work area, its top left corner stays visible.
- A change of size keeps the top left corner where it is, before the rule above
  is applied.

### 5.2 Level

- With Always on top on, the widget stays above other windows.
- With it off, which is the default, the widget sits below every ordinary window
  and above the desktop. Turning it off **MUST NOT** raise the widget.
- Opening and closing the menu leaves the level as it was.

### 5.3 Living on the desktop

- On Windows, Show Desktop **MUST** leave the widget visible. It still does after
  Explorer restarts, and the tray icon comes back then too. While the desktop
  cannot be found, Thyme keeps trying on every redraw and logs the loss and the
  recovery once each.
- On macOS, the widget is set to appear on every Space and to be left alone by
  Show Desktop and Mission Control. Nobody has seen this work yet: see section 13.

## 6. The tray icon

Called the menu bar icon on macOS.

- It is on by default (WD9), because it is the way to the menu without a mouse
  on a widget that never takes focus.
- A left click or a right click opens the menu. On Windows, so does choosing it
  from the keyboard.
- Its name and tooltip are Thyme.
- **MUST** be removed when Thyme exits from its menu.
- If the system does not show it when asked, Thyme tries again on every redraw
  until it is shown or turned off.
- It is drawn from the theme at the size the system asks for: 18 points on
  macOS, at double resolution.

It shows the panel as a rounded square with its outline, and two clock hands in
the time's colour, one pointing to twelve and the other to three. As fractions
of the icon's width, the outline is one sixteenth and the corner radius 0.22.

## 7. The menu

There is one menu. A right click on the widget opens it, as does the tray icon.
On macOS, so does a Control click on the widget.

| Order | Windows | macOS | What it does |
|---|---|---|---|
| 1 | Seconds | Seconds | shows or hides seconds |
| 2 | Scale | Scale | a submenu of the five steps, with the current one ticked |
| | separator | separator | |
| 3 | Always on top | Always on Top | section 5.2 |
| 4 | Start with Windows | Open at Login | section 8 |
| 5 | Show in tray | Show in Menu Bar | shows or hides the tray icon |
| | separator | separator | |
| 6 | Exit | Quit Thyme | saves the settings, removes the tray icon and ends Thyme |

- Each item that is on or off shows a tick when it is on. Show in tray is ticked
  when the icon is wanted, even while the system has not yet shown it.
- A fault that the person choosing from the menu needs to know about is a greyed
  line at the top of the menu, above a separator, for as long as it lasts:

| Line | Shown when |
|---|---|
| Settings file not understood: changes are not saved | the file was refused whole (section 9.2) |
| Settings could not be saved: see thyme.log | the last save failed |
| Start with Windows could not be changed: see thyme.log, or Open at Login in its place | the last attempt to change it failed |

- A choice takes effect at once and is saved.
- On Windows every item outside the Scale submenu has an access key.
- The menus are the system's own. On Windows, **MUST NOT** use undocumented calls
  to make them dark, so they may be light while Windows is dark.

## 8. Starting at sign in

Start with Windows on Windows, Open at Login on macOS. It is off until chosen,
and affects only the signed in user's account.

- The tick **MUST** show what will really happen at the next sign in, so it is
  read from the system each time the menu opens.
- If the state cannot be read, the item is unticked and greyed out. If it cannot be
  read at the moment of choosing, nothing is changed.
- The log says that it was turned on or off only when the system then reports so.
  Otherwise the log says that the change is not yet in effect.
- **MUST NOT** be possible to turn on when the program is somewhere that will not
  last, because the system would be left starting a file that is gone and that
  something else could replace. It can still be turned off.

| | Windows | macOS |
|---|---|---|
| Will not last | the temporary folder | the temporary folder, or anywhere outside an app bundle |
| Turned off by the system's own settings | Task Manager's Startup apps: the tick goes off | System Settings, Login Items: the tick goes off |
| Turned on again in Thyme | also clears Task Manager's disable for Thyme, and no other app's | asks the system to register Thyme |
| Waiting for the user's approval, or refused it before | does not arise | reads as off, and choosing it opens System Settings where it can be approved |

On Windows the tick is on only when the entry names this copy of the program.

## 9. Settings

Settings live in one JSON file, never beside the program, which may be somewhere
it cannot write. The format is part of this contract because people edit the
file by hand.

| Platform | File |
|---|---|
| Windows | `%LOCALAPPDATA%\Thyme\settings.json` |
| macOS | `~/Library/Application Support/Thyme/settings.json` |

| Field | Accepted | Default |
|---|---|---|
| `version` | `1` | none, it is required |
| `position` | an object of `x` and `y`, whole numbers of 32 bits | 120 and 120 |
| `scalePercent` | 75, 100, 125, 150 or 200 | 100 |
| `alwaysOnTop` | `true` or `false` | `false` |
| `showInTray` | `true` or `false` | `true` |
| `showSeconds` | `true` or `false` | `true` |
| `zones` | a list of zero to four objects of `label` and `timeZone` | the four below |

A `label` is one to three printable characters. A `timeZone` is an IANA name of
1 to 64 bytes. The default world clocks are:

| Label | Time zone |
|---|---|
| UTC | `UTC` |
| LDN | `Europe/London` |
| BER | `Europe/Berlin` |
| SAO | `America/Sao_Paulo` |

### 9.1 Reading

- The file is read once, at start. A missing file means the defaults, and is not
  a fault.
- A field that is missing, duplicated, of the wrong type or out of range takes
  its default, and the other fields keep their values. A `null` is the wrong
  type. One bad world clock costs the whole `zones` field.
- An unknown field is refused and ignored. One inside `position` or a world clock
  costs the whole of `position` or `zones`.
- The file is refused whole if it is over 4096 bytes, cannot be read, is not
  exactly one JSON object, or has no `version` or any other version. The
  defaults are used.
- Every refusal is logged by reason, with the field's name where it is one of
  those above.

### 9.2 Writing

- Settings are saved after a drag, after a menu change other than start at sign
  in, and on exit.
- A save writes every field, so a field that was refused is replaced in the file
  by its default.
- **MUST NOT** save over a file that was refused whole. It may be a broken hand
  edit or belong to a newer Thyme. The log says that the save was skipped.
- A save **MUST** leave either the old file or the new one, never part of each.
- A save that fails is logged and shown in the menu (section 7). The widget
  carries on.
- A crash in the middle of a save may leave a file named `settings.json.*.tmp`
  beside the settings. It is never read and is safe to delete.

## 10. The log

Thyme has no console, so the log is the only place a fault can show. It is
`thyme.log`, in the same folder as the settings.

- It holds one JSON object to a line.
- It is capped at 1 MiB. One earlier file is kept, as `thyme.log.1`. If the full
  log cannot be moved aside, it is emptied instead, and if that fails too, new
  records are dropped. The cap always holds.
- A start records Thyme's version, the version of Go that built it, the processor
  type, the display's DPI, whether the Windows desktop was found, where
  the settings came from, how many were refused, how many world clocks are shown
  and whether the tray icon was asked for and shown.
- Every menu choice that changes something records whether it came from the
  widget's menu or the tray's.
- The glow being left out, and its return, are logged.
- Redraw, display scaling, wake, tray icon and spoken time faults, and a contrast or
  transparency setting that cannot be read, all of which can repeat, are logged the first time and then each time their count doubles.
- **MUST NOT** log a setting's contents, a world clock's label or zone name, or a
  path, which would carry the user's name.
- If the log cannot be opened, Thyme runs without one.
- When Thyme cannot start, it logs why, and a system message says that it could not
  start and names the log. A second Thyme exiting is not a fault and shows nothing.

## 11. Security and privacy

- **MUST NOT** use the network, listen on a socket, or send telemetry of any
  kind. Networking code anywhere in Thyme's own code, Go or Objective-C, fails
  the checks.
- Runs as the signed in user and never asks for more.
- The only input from outside is the settings file, the system's own messages, its
  contrast and transparency settings, and the start at sign in state.
- Nothing is stored but the settings, the log, the leftover of an interrupted save
  (section 9.2) and, on macOS, an empty lock file named `thyme.lock` in the same
  folder.

Accepted: another program run by the same user can close the widget, open its
menu, or stop it starting. That program could already do anything Thyme can.

## 12. Distribution and budgets

- There is no installer, no automatic update and no code signing certificate.
- Windows gets one self contained program file for each processor.
- macOS gets `Thyme.app`. It is signed for the Mac it is built on and is not
  notarised, so it is for the builder's own Macs and not for handing out (WD11).
- The app's identifier is `com.thescottbot.thyme`. It is fixed here because macOS
  ties the login item and its approval to it, so changing it would lose both.
- The build step that makes `Thyme.app` **MUST** refuse a destination whose name
  does not end in `.app`, and **MUST** leave an existing app untouched if it
  fails before the new one is ready.

| Budget | Limit |
|---|---|
| Each program file, on either platform | 6 MiB |
| Working set on Windows after ten idle minutes with seconds on | 30 MB |
| Memory on macOS | not decided |

### 12.1 The app icon

`Thyme.app` has an icon in the same family as Punchline's: the panel as a
rounded tile with a heavy outline, and a round clock face with one hand pointing
to twelve and the other to three. It uses the panel, outline and time colours
from section 4.1.

- The tile is 824 parts in 1024 of the canvas, which is the macOS icon grid. The
  rest is clear.
- It is provided at every size a macOS icon set holds, 16 to 1024 pixels, each
  drawn at its own size.

| Part | Fraction of the tile's width |
|---|---|
| Outline | one sixteenth, and at least one pixel |
| Corner radius | 0.22 |
| Clock face radius | 0.27 |
| Clock face and hand stroke | 0.08, and at least one pixel |
| Minute hand, from the centre | 0.17 |
| Hour hand, from the centre | 0.12 |

## 13. Accessibility and known limits

- The window's accessible text is the name and the spoken time and date, such as
  `Thyme: 21:04, Tuesday 13 October 2026`. It is updated each minute (WD9).
- Every action is in the menu, which the keyboard can reach through the tray
  icon on Windows and the menu bar icon on macOS. With that icon hidden, the menu
  needs a mouse.
- No state is shown by colour alone. Ticks show what is on.

Known limits:

- A change of time zone is not followed by the local time and date until Thyme
  restarts. World clocks are unaffected, and the log records the change once.
- A hand edit to the settings takes effect at the next start.
- Task Manager's disable is read from a part of Windows that Microsoft does not
  document, so a Windows update could break that reading. So is Transparency
  effects, and then the glow would stay.
- On macOS, rebuilding the app changes its signature. Open at Login may then have
  to be turned off and on again.

Part of this contract on macOS, but not yet seen working by anyone. Checking them
was set aside on 7 November 2026:

- staying put through Show Desktop, Spaces, Mission Control and Stage Manager
- moving back on screen when a display is removed, and returning with the display
- opening the menu from the keyboard, through the menu bar icon
- VoiceOver reading the spoken time
- the time being right at once after sleep or a clock change

A fault in one of these is a bug like any other.

## 14. Changes

| Date | Change | Sections | Evidence |
|---|---|---|---|
| 13 October 2026 | Version 1: the Windows clock, WD1 to WD10 | all but the macOS parts | evaluation record, WE1 to WE8 |
| 13 October 2026 | The settings file needs a version, and a file refused whole is never saved over | 9 | deviations record |
| 13 October 2026 | Security pass: a display scaling Thyme cannot draw at is refused, and repeated faults are logged on doubling | 4.4, 10 | evaluation record, security pass |
| 13 October 2026 | The offline rule is enforced by a check | 11 | evaluation record, security pass |
| 13 October 2026 | Start with Windows cannot be turned on from the temporary folder | 8 | evaluation record, security pass |
| 7 November 2026 | macOS 13 or later on arm64 is supported, with its own menu words, menu bar icon, Open at Login and app bundle (WD11) | 1.1, 3.2, 5 to 9, 11 to 13 | `29d8f85` |
| 7 November 2026 | Both platforms follow the same decisions (WD13). On Windows, a frame that cannot be shown for want of a bitmap is now logged like any other redraw fault | 10 | `29d8f85` |
| 20 November 2026 | `Thyme.app` has an icon | 12.1 | `29d8f85` |
| 1 January 2027 | Version 2: this document, written from the software, and datum version 3.1 | all | this file |
| 1 January 2027 | Version 3: a later change wins over an older part | the introduction | this file |
| 1 January 2027 | A wake that fails is tried again, and a clock change is safe while starting | 3.2 | tests of the shared core |
| 1 January 2027 | A scale step too large for the display cannot be chosen or started with | 4.4 | tests of the shared core and the menu |
| 1 January 2027 | The widget returns with its display, is kept on screen after a scaling change, and starts from any accepted position | 5.1 | tests of the shared core and of placement |
| 1 January 2027 | The tray icon is tried again until it shows | 6, 7 | tests of the shared core |
| 1 January 2027 | The menu and a system message report faults that were only logged | 7, 9.2, 10 | tests of the shared core and the menu |
| 1 January 2027 | Start at sign in is not changed blind, is logged as it is, and can be approved after a refusal | 8 | tests of the shared core and the login item |
| 1 January 2027 | What an unknown field inside another costs, and what an interrupted save leaves, are written down | 9.1, 9.2, 11 | the software already did this |
| 1 January 2027 | The log's cap always holds, and repeated tray icon and spoken time faults are logged on doubling | 10 | tests of the log and the shared core |
| 1 January 2027 | The offline check covers Objective-C | 11 | tests of the check |
| 1 January 2027 | The menu bar icon is the keyboard's way to the menu on macOS, not yet seen working | 13 | none yet |
| 1 January 2027 | Version 4: the shared colours, widths, corner radius and glow come from release v1.1.0 of the Thyme theme. Nothing on screen changes | 4, 4.1 to 4.3 | tests of the theme, and every frame compared before and after |
| 1 January 2027 | Version 5: the glow is left out while the system asks for more contrast or less transparency, as the theme requires | 4.3, 5, 10, 11, 13 | tests of the shared core and the renderer |

These changes have no effect on the contract. They are listed once, so that
nothing since version 1 is missing:

| Date | Change | Commit |
|---|---|---|
| 20 November 2026 | macOS added to the automated checks, and system and build files ignored | `29d8f85` |
| 20 November 2026 | The app icon's image comparison allows for rounding between processors | `01823cb` |
| 1 January 2027 | A banner in the README | `a406ea8` |
| 1 January 2027 | A toolchain update for a published vulnerability | `7e29284` |
| 1 January 2027 | The layout table moves from `README.md` to `docs/BUILDING.md` | issue 1 |

WD3, WD6 and WD12 choose how Thyme is built and not what it does, so they are
recorded in the evaluation record only.
