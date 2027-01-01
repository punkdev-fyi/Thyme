# Building Thyme

Everything here is run from the repository root.

## Building and checking

With Go 1.27.5 (go.mod pins it, and a newer local toolchain downloads it
automatically):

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

[TESTING.md](../TESTING.md) lists every suite and check, and where each runs. This runs
all but the slowest of them, and needs a POSIX shell, which Git for Windows includes:

```bash
./build.sh
```

[README.md](../README.md) says how to turn on the git hooks.

## With mise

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

## The macOS app, step by step

`sh scripts/install-macos.sh` does all of this, and restarts Thyme. By hand,
with Go and the Xcode Command Line Tools:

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

## Release builds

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

`sh scripts/build-windows.sh .` does all three. There is no installer and the exe is
not signed ([SPECIFICATION.md](SPECIFICATION.md), section 12). Put it anywhere you can
write to and run it; Start with Windows remembers where.

## A released version

To build exactly a released version, check out its tag first, for example
`git checkout v1.0.0`; `go.sum` pins every dependency by checksum.

## Why not `go run` on Windows

`go run` builds the exe in a temporary folder and deletes it when Thyme exits, so
Start with Windows would record a path that no longer exists, and a sign in program
pointing at a deleted file in a temporary folder is a security weakness in its own
right. Thyme therefore greys out Start with Windows when it finds itself running from
the temporary folder.

## Why some limits exist

[SPECIFICATION.md](SPECIFICATION.md), section 13, lists the known limits. Behind them:

- Go reads the local time zone once per process, so a laptop that changes zone by
  itself when it crosses a border needs Thyme restarted.
- Task Manager's Startup state is in an undocumented registry value, and Thyme's
  reading of it rests on observation
  ([evaluation record](evaluation/ACTUAL_CONTRACT_EVALUATION.md), WE6 Plan).
  Transparency effects is read from another. Either may need revisiting if Windows
  changes it.
- A rebuilt macOS bundle has a new ad hoc signature, so the system may treat it as a
  new app.
- The calls that would make Windows' menus dark are undocumented, so Thyme does not use
  them.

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
