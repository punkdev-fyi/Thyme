![Thyme: A very small desktop clock with up to four world clocks](docs/banner.svg)

# Thyme

A very small desktop clock for Windows and macOS, written in Go. One theme (neon
violet on a dark panel): local time with seconds, a date line and up to four
world clocks, on a borderless window you can drag anywhere.

Version 1.0.0. Runs on Windows 10 version 1703 or later and Windows 11, on
amd64 and arm64, and on macOS 13 or later on Apple silicon.

## Using it

Right click the widget, or click the tray icon, for the menu: Seconds, Scale,
Always on top, Start with Windows, Show in tray, Exit. From the keyboard,
Win+B reaches the tray; arrow to the Thyme icon and press Enter. Drag the
widget anywhere; it remembers where you leave it, and comes back there when its
display does. If settings are not being saved, or start at sign in could not be
changed, a greyed line at the top of the menu says so.

The glow is left out while the system asks for more contrast or less transparency:
a contrast theme, or Transparency effects off, on Windows; Increase contrast or
Reduce transparency on macOS.

Start with Windows adds Thyme to your sign in programs for your account only.
Its tick shows what will really happen: if you disable Thyme in Task
Manager's Startup apps, the tick goes off, and ticking it again re-enables it
there too.

On macOS, right click or Control click the widget, or click its menu bar icon.
The same menu reads Seconds, Scale, Always on Top, Open at Login, Show in Menu
Bar, Quit Thyme. Open at Login's tick also shows what will really happen: if you
turn Thyme off in System Settings, Login Items, the tick goes off.

## Installing from source

### macOS

With Go, the Xcode Command Line Tools and a clone of this repository, from the
repository root:

```bash
MACOSX_DEPLOYMENT_TARGET=13.0 go build -trimpath -ldflags "-s -w" -o thyme ./cmd/thyme
```

```bash
go run ./tools/macbundle thyme Thyme.app
```

```bash
mv Thyme.app /Applications/ && open /Applications/Thyme.app
```

The bundle is signed ad hoc, not notarised, so it is for the Macs you build it
on; it needs no Apple account. Without the bundle, `./thyme` and `go run
./cmd/thyme` still run, but Open at Login is greyed out, because it registers a
bundle. To update, choose Quit Thyme, pull and repeat these steps.

Or let one script build it, install it and restart it, the first time or any other:

```bash
sh scripts/install-macos.sh
```

### Windows

There is no installer. With Go and a clone of this repository, build the exe
into a folder of your own, from the repository root in PowerShell, then start
it:

```powershell
go build -trimpath -ldflags "-H windowsgui -s -w" -o $env:LOCALAPPDATA\Thyme\thyme.exe ./cmd/thyme
```

```powershell
& $env:LOCALAPPDATA\Thyme\thyme.exe
```

No settings are needed; the first run uses the defaults below and writes
`settings.json` the first time something changes. To update, end Thyme from
its menu (Exit), pull, and build again.

Do not use `go run` for everyday use. It builds the exe in a temporary folder
and deletes it when Thyme exits, so Start with Windows would record a path
that no longer exists, and a sign in program pointing at a deleted file in a
temporary folder is a security weakness in its own right. Thyme therefore greys
out Start with Windows when it finds itself running from the temporary folder.

To build exactly a released version, check out its tag first, for example
`git checkout v1.0.0`; `go.sum` pins every dependency by checksum.

## Building

From the repository root, with Go 1.27.5 (go.mod pins it, and a newer local
toolchain downloads it automatically):

```bash
go test ./...
```

```bash
go run ./tools/repocheck
```

The Windows executable, built from any host (the macOS build runs only on a
Mac, because its shell uses cgo and the macOS SDK):

```bash
CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -trimpath -ldflags "-H windowsgui" -o thyme.exe ./cmd/thyme
```

The same from PowerShell, where variables are set before the command rather
than in front of it (use `amd64` for an x64 machine):

```powershell
$env:CGO_ENABLED = "0"; $env:GOOS = "windows"; $env:GOARCH = "arm64"; go build -trimpath -ldflags "-H windowsgui" -o thyme.exe ./cmd/thyme
```

TESTING.md lists every suite and check, and where each runs. This runs all but
the slowest of them, and needs a POSIX shell, which Git for Windows includes:

```bash
./build.sh
```

Turn the git hooks on once per clone:

```bash
git config core.hooksPath .githooks
```

They run `build.sh` before each commit and push. They also want commit messages
written as `type(scope): summary` with a short body, refuse attribution lines,
and push only `main` and tags.

### With mise

[mise](https://mise.jdx.dev) is optional, and its tasks are for a Mac. It fetches the
right Go and gives each job one command. Install it with `brew install mise`, then run
`mise trust` here once. Each task only calls a script or a go command, which work
without mise.

| Command | What it does |
|---|---|
| `mise run check` | Every check, with the race detector, then the builds |
| `mise run test` | The tests only |
| `mise run refresh` | Builds Thyme, installs it in Applications and restarts it |
| `mise run windows` | Builds both Windows programs in this folder |
| `mise run vulnerabilities` | Looks for known vulnerabilities, which needs the network |
| `mise run fuzz` | Tries the settings parser with random files for 30 seconds |
| `mise run hooks` | Turns on the git hooks |

### Release builds

A release exe is the build above with symbols stripped (`-s -w`), for each
architecture, then checked against the 6 MiB size budget:

```bash
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -s -w" -o thyme_amd64.exe ./cmd/thyme
```

```bash
CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -trimpath -ldflags "-H windowsgui -s -w" -o thyme_arm64.exe ./cmd/thyme
```

```bash
go run ./tools/sizecheck thyme_amd64.exe thyme_arm64.exe
```

`sh scripts/build-windows.sh .` does all three. There is no installer and the exe is not signed (specification section 12). Put it
anywhere you can write to and run it; Start with Windows remembers where.

## Settings

Thyme keeps its settings in `%LOCALAPPDATA%\Thyme\settings.json` on Windows and
`~/Library/Application Support/Thyme/settings.json` on macOS, never beside the
program. The file is JSON. A hand edit takes effect the next time Thyme starts;
a running Thyme does not watch the file.

```json
{
  "version": 1,
  "position": { "x": 120, "y": 120 },
  "scalePercent": 100,
  "alwaysOnTop": false,
  "showInTray": true,
  "showSeconds": true,
  "zones": [
    { "label": "UTC", "timeZone": "UTC" },
    { "label": "LDN", "timeZone": "Europe/London" },
    { "label": "BER", "timeZone": "Europe/Berlin" },
    { "label": "SAO", "timeZone": "America/Sao_Paulo" }
  ]
}
```

Those are also the defaults.

Thyme also writes a log, `thyme.log` in the same folder, capped at 1 MiB with
one previous file kept as `thyme.log.1`. It records start up, rejected
settings by field and reason, and faults; never the settings file's contents
or any path beyond the folder name.

| Field | Meaning | Accepted values |
|---|---|---|
| `version` | the settings format | `1` only |
| `position` | top left corner: physical pixels of the virtual screen on Windows, points from the top left of the main display on macOS | whole numbers `x` and `y`, negative allowed; Thyme pulls the widget back on screen |
| `scalePercent` | size relative to the design size | `75`, `100`, `125`, `150` or `200` |
| `alwaysOnTop` | keep above other windows | `true` or `false` |
| `showInTray` | show the tray icon, the keyboard's way to the menu | `true` or `false` |
| `showSeconds` | show seconds; off wakes once a minute instead of once a second | `true` or `false` |
| `zones` | world clocks, zero to four | each a `label` of one to three printable characters and a `timeZone` IANA name such as `Europe/London` |

Only `version` is required, though Thyme writes every field and logs one that is
missing. No other field is allowed. A field that is
missing, unknown, duplicated, of the wrong type or out of range is replaced by
its default, and the rejection is logged by field name and reason, never the
file's contents. A file over 4096 bytes, one that is not a single JSON object,
or one without `"version": 1` is ignored whole: the defaults are used and Thyme
does not save over it, so nothing it could not understand is destroyed. An
unknown time zone name is not a settings error: that world clock is left out,
and the log gives its position in the list and the reason.

## Known limitations

- A change of the system's time zone while Thyme runs (for example a laptop
  with automatic time zone crossing a border) is not followed by the local time
  until Thyme restarts; the world clocks are unaffected, and the log records
  the change. Go reads the local zone once per process.
- English only (WD7).
- Task Manager's Startup state is kept in an undocumented registry value;
  Thyme's reading of it rests on observation (see
  docs/evaluation/ACTUAL_CONTRACT_EVALUATION.md, WE6 Plan) and may need
  revisiting if Windows changes it. Transparency effects is read from another
  undocumented value.
- On macOS, a rebuilt bundle has a new ad hoc signature, so the system may treat
  it as a new app: if Open at Login stops working after an update, turn it off
  and on again.
- The menus are Windows' standard menus. Thyme does not use the undocumented
  calls that make them dark (specification Part 1.2), so they may be light
  while Windows is set to dark.

## Layout

| Path | Holds |
|---|---|
| `internal/theme` | every visual constant: the shared ones from the Thyme theme, the clock's own written here |
| `internal/clockmodel` | zones, displayed strings, next wake |
| `internal/settings` | settings type, bounds, defaults, load, save |
| `internal/render` | one frame into a premultiplied BGRA buffer |
| `internal/placement` | work area clamping and scale arithmetic |
| `internal/desktop` | the shell: `core.go` decides, and the Windows and macOS files carry that out; the only package touching the OS |
| `cmd/thyme` | the entry point, wiring only |
| `internal/product` | the product name, once |
| `third_party/jetbrainsmono` | the vendored font, its licence and digests, and the package that embeds it |
| `internal/eventlog` | the capped log file, and path free error reasons |
| `internal/repocheck`, `tools/repocheck` | the import boundary check, the network checks and the prose scan |
| `tools/sizecheck` | the release build size budget |
| `build.sh`, `scripts` | every check, and the install, Windows build and vulnerability scripts |
| `mise.toml` | one command for each everyday job, for mise |
| `tools/macbundle` | wraps the macOS binary in a signed app bundle, with the icon `internal/render` draws |

## Specification

[docs/SPECIFICATION.md](docs/SPECIFICATION.md) is the contract of what Thyme is.
If Thyme does something else, that is a bug. Every change to what Thyme does is
added there, or in a new file beside it, in the same commit or an earlier one.

Thyme applies [ENGINEERING_DATUM.md](https://github.com/punkdev-fyi/datum/blob/main/ENGINEERING_DATUM.md)
version 3.1.

[SECURITY.md](SECURITY.md) says what Thyme trusts and which risks are accepted.

## Where it came from

Written from a project specification of 13 October 2026 that was never added to
the repository; docs/SPECIFICATION.md says how the present one was made. The
original described behaviour observed in DeskTick. Thyme is a clean room
reimplementation: that specification was the only input, no DeskTick source was read, and nothing of DeskTick's code, name,
icons or images is used. Thyme is not affiliated with DeskTick.

## Licence

MIT, copyright TheScottBot. See LICENSE.

The colours, outline, divider width, corner radius and glow come from the
[Thyme theme](https://github.com/punkdev-fyi/thyme-theme), release v1.1.0, also MIT
and copyright TheScottBot.

The embedded typeface is JetBrains Mono, copyright 2020 The JetBrains Mono
Project Authors, under the SIL Open Font Licence 1.1, whose text is in
`third_party/jetbrainsmono/OFL.txt`. PROVENANCE.md records where it came from.
