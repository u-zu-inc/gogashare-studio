# html2exe-cli reference

## Commands

```
html2exe-cli [-lang <code>] build <input> [options]
html2exe-cli [-lang <code>] analyze <input> [-json]
html2exe-cli icons [-json]
html2exe-cli languages [-json]
html2exe-cli version [-json]
html2exe-cli help
```

`build` may be omitted when the first argument is a path:
`html2exe-cli <input> [options]`.

Input is a game folder, a single `.html`/`.htm` file, or a `.zip`
containing the game. The entry page is the `-entry` value if given,
else `index.html`, else the shallowest `.html` in the tree; the folder
containing the entry page becomes the game root.

## Build options

| Option | Values | Default |
|---|---|---|
| `-name` | string | HTML `<title>`, else folder/file name |
| `-entry` | file name | auto-detect |
| `-width` / `-height` | pixels | HTML analysis, else fitted to the builder's screen |
| `-mode` | `lite` \| `full` \| `steam` | `lite` (GUI default: `full`) |
| `-display` | `auto` \| `scroll` \| `fit` | `auto` (`fit` if analysis finds the game larger than the screen) |
| `-window` | `window` \| `maximized` \| `fullscreen` | `window` (`maximized` for fluid full-screen games) |
| `-icon` | `default` \| `preset:<1-12\|name>` \| path to `.ico`/`.png`/`.jpg` | game favicon if found, else default |
| `-out` | folder | none (output stays in `dist-exe` next to the CLI) |
| `-no-analyze` | flag | analysis on |
| `-json` | flag | human-readable logs |
| `-quiet` | flag | logs on |
| `-lang` | language code | Windows display language |

`_runtime` and `dist-exe` sit next to the CLI. If that folder cannot be
written to, `%LOCALAPPDATA%\Html2Exe` is used; `HTML2EXE_HOME` overrides both.

Precedence: defaults → HTML analysis → explicit flags.

Preset icon names are localized; `preset:<number>` always works, and
both the Japanese original name and the current UI language's name are
accepted. `html2exe-cli icons` lists them in the current language.

## JSON output

Build success (`-json`, exit 0):

```json
{"ok":true,"exe":"C:\\...\\dist-exe\\MyGame.exe","bytes":5728768,
 "mode":"lite","title":"MyGame","width":1280,"height":720,
 "display":"auto","window":"window",
 "recommendations":["...localized log lines..."]}
```

Steam mode success adds `"folder"` (the depot folder); `exe` is the
launch exe inside it and `bytes` is the folder's total size:

```json
{"ok":true,"exe":"C:\\...\\dist-exe\\MyGame_steam\\MyGame.exe",
 "folder":"C:\\...\\dist-exe\\MyGame_steam","bytes":270408113,
 "mode":"steam","title":"MyGame","width":1280,"height":720,
 "display":"auto","window":"window"}
```

Build or analysis failure (`-json`, exit 1): `{"ok":false,"error":"..."}`.
Wrong command line (exit 2) uses the same form. With `-json`, progress lines
go to standard error, so standard output holds the result only. Options may
come before or after the input.

Analyze (`-json`, exit 0):

```json
{"ok":true,"recommendation":{"entry":"game.html","title":"MyGame",
 "width":960,"height":540,"fixedSize":true,"flexible":false,
 "oversize":false,"portrait":false,"iconPath":"...","log":["..."]}}
```

Recommendation fields are omitted when empty. `recommendations` /
`log` lines are in the selected UI language; treat them as display
text, not stable identifiers.

## Exit codes

- `0` success
- `1` build/analysis failure (see `error` in JSON mode)
- `2` usage error (missing input, unknown flag, unknown mode, display or window value)

## Language selection

Order: `-lang` flag → `HTML2EXE_LANG` environment variable → saved
GUI setting (`%LOCALAPPDATA%\Html2Exe\language.txt`) → Windows display
language → English.

`html2exe-cli languages [-json]` lists the 70 codes with their native names
(`{"ok":true,"languages":[{"code":"ja","name":"日本語"}, ...]}`).
Regional tags are normalized (`en-US`→`en`, `zh-TW`/`zh-HK`→`zh-Hant`,
`zh-CN`→`zh-Hans`, `pt-BR`→`pt`). Unsupported codes fall back to
English rather than failing.

## How the generated exe works

- **Lite:** a small Go player with the game embedded, served over
  `127.0.0.1` into a WebView2 window (fetch / ES modules / WASM /
  COOP-COEP for Godot and Unity web exports work). Save data lives in
  `%LOCALAPPDATA%\Html2ExeGames\<title>`. If WebView2 is missing, a
  localized message tells the player how to install it.
- **Full:** an Electron app zipped and appended to a self-extracting
  stub. First launch extracts to
  `%LOCALAPPDATA%\Html2ExeFull\<title>\<version-hash>` and runs from
  there; later launches start immediately. A small window with
  a progress bar shows meanwhile.
- **All modes:** starting a game that is already open shows its window instead
  of a second copy, so the save cannot split.

## Troubleshooting

- **First build is slow / seems stuck:** it is downloading Go or
  Node.js + Electron. Watch the log lines; do not kill it early.
- **`SHA-256 mismatch`:** a download was cut off or changed. Nothing from it
  was used. Run again; if it repeats, stop and tell the user.
- **`go build failed`:** usually no network on first run, or an
  antivirus blocking the freshly downloaded toolchain in `_runtime`.
  Retry once; check that `_runtime` is writable.
- **Black screen in the generated game:** wrong entry page is the
  usual cause — rebuild with `-entry <correct page>`. Also confirm
  the game works when served over HTTP (not only `file://`).
- **Game window too big/small:** pass explicit `-width`/`-height`,
  and `-display fit` to always shrink the whole game into the window.
- **Icon not applied:** use a square `.png`/`.ico`; check the log for
  an "icon setup skipped" line with the reason.
- **Player reports a Windows warning:** unsigned-exe SmartScreen.
  "More info → Run anyway". See SKILL.md for the full explanation to
  give users.
- **Save data disappeared after rebuild:** the title changed. Rebuild
  with the same `-name` as before.
