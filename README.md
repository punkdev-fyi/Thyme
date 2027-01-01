![Thyme: A very small desktop clock with up to four world clocks](docs/banner.svg)

# Thyme

A very small desktop clock for Windows and macOS. It shows the local time, the date
and up to four world clocks, neon pink on a dark panel you can drag anywhere. It never
takes the keyboard from what you are doing, and never uses the network.

Version 1.0.0. Runs on Windows 10 version 1703 or later and Windows 11, on amd64 and
arm64, and on macOS 13 or later on Apple silicon.

<p align="center">
<img src="docs/images/thyme.png" alt="The clock on a plain background: 10:08:42 in large pink figures with Friday 14 May 2027 beneath, and beside them the times in New York, Paris, Tokyo and Sydney, on a dark panel with a soft pink glow">
</p>

<p align="center"><em>Drawn by Thyme itself, at 200 percent, with an invented time and world clocks. The
background is not part of it.</em></p>

## Installing

Thyme is built from source, so you need [Go](https://go.dev) and a clone of this
repository. It is not signed for handing out to others.

### macOS

With the Xcode Command Line Tools, this builds Thyme, puts it in Applications and starts
it. To update, pull and run it again.

```bash
sh scripts/install-macos.sh
```

### Windows

In PowerShell, build Thyme into a folder of your own, then start it:

```powershell
go build -trimpath -ldflags "-H windowsgui -s -w" -o $env:LOCALAPPDATA\Thyme\thyme.exe ./cmd/thyme
```

```powershell
& $env:LOCALAPPDATA\Thyme\thyme.exe
```

To update, choose Exit in Thyme's menu, pull and build again. Don't use `go run`: it deletes
the program when Thyme exits, so it could not start when you sign in.

## Using it

Right click the clock, or click its icon in the tray or menu bar:

- **Seconds**, **Scale** and **Always on top** change how it looks and sits.
- **Start with Windows**, or **Open at Login**, starts it when you sign in. The tick
  shows what will really happen, even if the system's own settings turn it off.
- **Show in tray**, or **Show in Menu Bar**, shows or hides the icon.

From the keyboard on Windows, press Win+B, arrow to Thyme and press Enter.

Drag the clock anywhere: it remembers where you leave it. A greyed line at the top of
the menu tells you if something could not be saved or changed. The glow is left out while the system asks for more contrast or
less transparency.

The world clocks are chosen in a small settings file, described in
[docs/SETTINGS.md](docs/SETTINGS.md).

## Known limitations

- If the computer's time zone changes, the local time follows it only after Thyme
  restarts. The world clocks are unaffected.
- English only.
- On macOS, Open at Login may need turning off and on again after an update.
- On Windows, the menu may be light while Windows is dark.

The [specification](docs/SPECIFICATION.md) has the rest, in section 13.

## More

| | |
|---|---|
| [docs/SETTINGS.md](docs/SETTINGS.md) | The settings file, its fields and the log |
| [docs/BUILDING.md](docs/BUILDING.md) | Every build, step by step, and where the code is |
| [docs/SPECIFICATION.md](docs/SPECIFICATION.md) | The contract of what Thyme is. Anything else it does is a bug |
| [SECURITY.md](SECURITY.md) | What it trusts, and the risks accepted |
| [TESTING.md](TESTING.md) | Every suite and check |
| [CHANGELOG.md](CHANGELOG.md) | What has changed |

## Working on it

This runs every check but the slowest. On Windows, run it in Git Bash.

```bash
./build.sh
```

Turn the git hooks on once per clone:

```bash
git config core.hooksPath .githooks
```

They run `build.sh` before each commit and push. They also want commit messages
written as `type(scope): summary` with a short body, refuse attribution lines, and push
only `main` and tags.

On a Mac, [mise](https://mise.jdx.dev) is optional and gives each job one command: run
`mise trust` here once, then `mise run` with `check`, `test`, `refresh`, `windows`,
`vulnerabilities`, `fuzz` or `hooks`. `refresh` updates the installed clock.

A change to what Thyme does goes in the specification too, in the same commit or an
earlier one. Thyme applies the
[engineering datum](https://github.com/punkdev-fyi/datum/blob/main/ENGINEERING_DATUM.md),
version 3.1.

## Where it came from

Thyme is a clean room reimplementation of behaviour observed in DeskTick. Its only
input was a written specification: no DeskTick source was read, and none of its code,
name, icons or images is used. Thyme is not affiliated with DeskTick.

## Licence

MIT, copyright TheScottBot. See [LICENSE](LICENSE). The look comes from the
[Thyme theme](https://github.com/punkdev-fyi/thyme-theme), release v1.1.0, also MIT and
copyright TheScottBot.

The typeface is JetBrains Mono, copyright 2020 The JetBrains Mono Project Authors,
under the [SIL Open Font Licence 1.1](third_party/jetbrainsmono/OFL.txt).
[PROVENANCE.md](PROVENANCE.md) records where it came from.
