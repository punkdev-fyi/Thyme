# Settings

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

Those are also the defaults. No settings are needed: the first run uses them, and
writes `settings.json` the first time something changes.

## The fields

| Field | Meaning | Accepted values |
|---|---|---|
| `version` | the settings format | `1` only |
| `position` | top left corner: physical pixels of the virtual screen on Windows, points from the top left of the main display on macOS | whole numbers `x` and `y`, negative allowed; Thyme pulls the widget back on screen |
| `scalePercent` | size relative to the design size | `75`, `100`, `125`, `150` or `200` |
| `alwaysOnTop` | keep above other windows | `true` or `false` |
| `showInTray` | show the tray icon, the keyboard's way to the menu | `true` or `false` |
| `showSeconds` | show seconds; off wakes once a minute instead of once a second | `true` or `false` |
| `zones` | world clocks, zero to four | each a `label` of one to three printable characters and a `timeZone` IANA name such as `Europe/London` |

## Missing and bad values

Only `version` is required, though Thyme writes every field and logs one that is
missing. No other field is allowed. A field that is
missing, unknown, duplicated, of the wrong type or out of range is replaced by
its default, and the rejection is logged by field name and reason, never the
file's contents. A file over 4096 bytes, one that is not a single JSON object,
or one without `"version": 1` is ignored whole: the defaults are used and Thyme
does not save over it, so nothing it could not understand is destroyed. An
unknown time zone name is not a settings error: that world clock is left out,
and the log gives its position in the list and the reason.

## The log

Thyme also writes a log, `thyme.log` in the same folder, capped at 1 MiB with
one previous file kept as `thyme.log.1`. It records start up, rejected
settings by field and reason, and faults; never the settings file's contents
or any path beyond the folder name.

The full rules are in [SPECIFICATION.md](SPECIFICATION.md), sections 9 and 10.
