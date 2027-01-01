# Implementation deviations

Every departure from the project specification or from ENGINEERING_DATUM.md
version 3.1: the rule, what is done instead, why, the author's decision, and the covering test.

The project moved from datum version 2 to version 3.1 on 1 January 2027. Entries
dated before then cite version 2, and cite version 1 of the specification by its
own numbering, which docs/SPECIFICATION.md maps to the present one.

The entries under "No longer departures" are kept as history. Each says what
changed.

## Tests on windows/arm64 run without the race detector

- Rule: the specification's WE1 asks for `go test -race` on every package that
  runs on the runner, and datum 0.10 asks for the language's memory analysis in
  CI.
- Instead: the `windows-11-arm` runner runs `go test -count=1 ./...` without
  `-race`. The `ubuntu-24.04` and `windows-2025` runners run the same suites
  with `-race`.
- Why: Go has no race detector on windows/arm64 (read in 1.27.2, and again in
  1.27.5, from
  `src/internal/platform/supported.go`, and seen for real: `go test -race`
  prints that it is not supported on windows/arm64). The arm64 runner is
  kept because the rasteriser's floating point results can differ by
  architecture, and the author's machine is arm64.
- Author's decision: 13 October 2026, option (b) of the WE1 question recorded in
  docs/evaluation/ACTUAL_CONTRACT_EVALUATION.md.
- Covering test: the same suites with `-race` on the two amd64 runners; the
  `race: false` matrix entry in `.github/workflows/ci.yml`.

## DPI awareness set by API call, not by manifest

- Rule: Microsoft Learn (SetProcessDpiAwarenessContext, read 13 October 2026)
  recommends setting a process's DPI awareness in its manifest.
- Instead: Thyme calls `SetProcessDpiAwarenessContext` with Per Monitor v2 as
  its first act, as the specification's Part 1 and WE5 describe.
- Why: the specification asks for it at start up, and a manifest needs a
  resource compiled into the exe, which the project otherwise avoids. The call
  is made before any window exists, which is the documented condition for it
  to work. A failure is logged at start.
- Author's decision: follows the specification; recorded for review.
- Covering test: none automated; the WE5 author gate checks crisp rendering
  across monitors of different scaling.

## Commit messages before 1 January 2027 are not checked

- Rule: datum 3.1, 0.1, gives every commit message a type, a scope and a body.
- Instead: `.githooks/check-history.sh` starts after commit `01823cb`, the last
  one made before the rule was followed. Every later message is checked.
- Why: those commits are published, and rewriting published history is worse
  than an untidy message.
- Author's decision: follows datum 0.1, which forbids rewriting published history
  without being asked; recorded for review.
- Covering test: the commit message step in `.github/workflows/ci.yml`.

## No longer departures

### The settings file carries a version field

- Closed: 1 January 2027, because section 9 of the specification now requires the version field.
- Rule: the specification's WE3 lists six settings fields and no version; WD6
  calls the file six fields.
- Instead: a seventh member, `"version": 1`, is required. A missing or other
  version refuses the whole file: the defaults are used and the file is
  protected from being saved over.
- Why: datum 0.17 rule 7 forbids accepting input without a version check, and
  0.11 requires breaking changes to be versioned. Protecting the file means an
  older Thyme never destroys a newer one's settings.
- Author's decision: 13 October 2026, the WE3 version question, option
  "add version, no clobber".
- Covering test: `TestParse_VersionProblemsYieldDefaultsAndForbidOverwriting`.

### Overwrite protection covers every whole file refusal, not only version

- Closed: 1 January 2027, because section 9.2 of the specification now protects every file refused whole.
- Rule: the author's version decision protects a file of an unknown version.
- Instead: `LoadReport.OverwriteAllowed` is false for every file that existed
  but was refused whole: unreadable, over the size bound, not one JSON object,
  or of a missing or other version.
- Why: each of these is a file Thyme did not understand, most likely a broken
  hand edit, and saving defaults over it would destroy the user's work with
  nothing to say so. A missing file is still written normally.
- Author's decision: proposed by the agent and accepted by the author, 13
  October 2026.
- Covering tests: `TestParse_VersionProblemsYieldDefaultsAndForbidOverwriting`
  and `TestLoad_EveryWholeFileRefusalForbidsOverwriting`.

### Per field decoding in place of DisallowUnknownFields at the top level

- Closed: 1 January 2027, because section 9.1 of the specification now says that a bad field costs only itself, and names no decoder.
- Rule: WD6 option (a) names `encoding/json` with `DisallowUnknownFields`.
- Instead: the top level object is read member by member with
  `json.Decoder.Token`, unknown members are rejected individually, and each
  known member is decoded on its own. Nested objects (position and each zone)
  are read the same way and must hold exactly their members.
- Why: WE3 requires a rejection to cost only that field, which a whole
  document `DisallowUnknownFields` decode cannot do: one unknown member fails
  everything. Reading members individually also catches duplicate members,
  which `encoding/json` resolves silently by letting the last one win, and a
  JSON `null`, which it silently treats as the zero value. Unknown fields are
  still rejected, as datum 0.11 requires.
- Author's decision: the requirement is the author's (WD6 and WE3); the
  mechanism is the agent's, recorded here for review.
- Covering tests: `TestParse_SpecificationRejectionsHaveDistinctReasons`,
  `TestParse_DuplicateTopLevelFieldFallsBack`, `TestParse_RejectsEachFieldLevelProblem`.

### A product package beside those of Part 2

- Closed: 1 January 2027, because the package table is now the layout table in docs/BUILDING.md, which lists it.
- Rule: the specification's Part 2 table lists the packages.
- Instead: `internal/product` holds the WD2 name constant, standard library
  only.
- Why: WD2 requires the name once, as a constant, with every derived string
  built from it. Both `internal/settings` (the settings folder) and the shell
  (exe, Run value, mutex, tooltip) need it, and the pure packages may not
  import the shell, so neither existing home works.
- Author's decision: proposed by the agent and accepted by the author, 13
  October 2026.
- Covering test: `TestRelativeFilePath_IsDerivedFromTheProductName`; the
  import boundary check covers the new package like every other.

### An event log package beside those of Part 2

- Closed: 1 January 2027, because the package table is now the layout table in docs/BUILDING.md, which lists it.
- Rule: the specification's Part 2 table lists the packages; Part 5 asks for a
  size capped JSON lines log beside the settings file, one previous file kept.
- Instead: `internal/eventlog` holds the rotating file, the log's path and the
  helper that strips paths from errors. Standard library only.
- Why: the rotation rules and the path stripping are decisions with tests, and
  datum Part 3 keeps such decisions out of the shell, where nothing can test
  them. No existing package owns logging.
- Author's decision: proposed by the agent and accepted by the author, 13
  October 2026.
- Covering tests: `internal/eventlog`.

### The macOS shell is built with cgo

- Closed: 1 January 2027, because the rule in TESTING.md now covers Windows builds only.
- Rule: TESTING.md states that shipped builds are always `CGO_ENABLED=0`.
- Instead: the macOS build sets no such flag. `internal/desktop` holds
  Objective-C in `appkit_darwin.m`, reached through cgo, and that file and the
  Go files that call it build only under `darwin && cgo`. Windows builds are
  still `CGO_ENABLED=0`.
- Why: AppKit is an Objective-C framework. A window needs subclasses and
  delegates that call back into Thyme, which from pure Go would mean a third
  party dependency and hand written runtime calls. Consequence: macOS builds
  run on a Mac, not from any host. Without cgo, darwin builds the same stub as
  any other host, so the module still builds and vets everywhere.
- Author's decision: 7 November 2026, WD12.
- Covering test: `go vet` with `GOOS=darwin CGO_ENABLED=0` in CI; `"C"` is a
  forbidden import outside the shell, proven by
  `TestFindForbiddenImports_FlagsEveryForbiddenImportInPurePackages`.

### The glow is drawn whatever the system's contrast settings are

- Closed: 1 January 2027, because section 4.3 of the specification now requires the
  glow to be left out then, and Thyme does so.
- Rule: the Thyme theme's specification, 2.3, release v1.1.0, requires the glow to
  be left out when the system asks for more contrast or less transparency, if the
  tool can tell.
- Instead: Thyme always draws it, and does not ask the system.
- Why: Thyme took the theme's values on the condition that nothing on screen
  changed. The text is on an opaque panel, so its contrast does not depend on the
  glow.
- Author's decision: nothing on screen should change, 1 January 2027. Whether to
  follow the rule later is open.
- Covering test: the golden images, which all have the glow.
