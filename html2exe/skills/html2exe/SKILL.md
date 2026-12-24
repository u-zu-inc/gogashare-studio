---
name: html2exe
description: Convert an HTML5 game (folder, single .html, or .zip) into a single double-clickable Windows .exe using the Html2Exe CLI. Use when the user asks to package, export, or ship a web/HTML game as a Windows executable, or to check what settings Html2Exe would recommend for a game. UI and messages support 70 languages.
---

# Html2Exe — HTML game to Windows exe

Html2Exe turns an HTML5 game into one Windows `.exe` file. Players just
double-click it: no installer, no extra files. This skill drives the
command-line version, `html2exe-cli.exe`, which is built for agents and
scripts (JSON output, stable exit codes).

## Prerequisites

- Windows x64 PC with `html2exe-cli.exe` available. It normally sits
  next to `Html2Exe.exe` (the GUI) and shares the `_runtime` and
  `dist-exe` folders with it. The CLI embeds its templates and icons,
  so it also works on its own.
- Locate the CLI in this order:
  1. `$env:HTML2EXE_CLI` if set
  2. `html2exe-cli` on `PATH`
  3. Next to the GUI app, e.g. `%USERPROFILE%\Html2Exe\html2exe-cli.exe`
     or wherever the user installed Html2Exe — ask the user if unsure.
- First build downloads portable Go (~70 MB, lite mode) or Node.js
  (~30 MB, full/steam mode) into `_runtime` next to the CLI. No admin rights
  needed. Expect the first build to take a few minutes; later builds
  are fast. Tell the user this before the first run.

## Install this skill

Copy the `html2exe` folder into your agent's skills directory, e.g.:

- Claude Code: `~/.claude/skills/html2exe/` (or `.claude/skills/` in a project)
- Codex: `~/.codex/skills/html2exe/`
- Other agents: wherever that agent loads `SKILL.md` folders from.

The CLI exe is intentionally **not** bundled in the skill zip: it is
~10 MB and updates independently, so always use the CLI from the
current Html2Exe release (GitHub Releases) instead of a stale copy.

## Basic workflow

1. (Optional) Preview the recommended settings:

   ```
   html2exe-cli analyze <game-folder|.html|.zip> -json
   ```

   Returns title, entry page, detected size, and recommendations.

2. Build, always with `-json` so you can parse the result:

   ```
   html2exe-cli build <game-folder|.html|.zip> -json
   ```

   Success: `{"ok":true,"exe":"<path>","bytes":12345,"mode":"lite",...}`
   Failure: `{"ok":false,"error":"..."}` and exit code 1
   (2 = usage error).

3. Report the exe path and size to the user, plus the SmartScreen
   note below when they plan to distribute it.

HTML analysis auto-applies title, entry page, size, display mode, and
favicon icon when detectable. Explicit flags always win. Use
`-no-analyze` to disable.

## Choosing steam vs full vs lite

- `-mode steam`: Electron app as a folder (`dist-exe/<title>_steam/`),
  ready to upload as a SteamPipe depot. **Recommended for selling on
  Steam** — no self-extraction, runs under Proton / Steam Deck.
  JSON adds `"folder":...`; `exe` is the launch exe inside the folder
  and `bytes` is the folder's total size. Steamworks features
  (achievements, Steam Cloud API, overlay integration) are NOT
  included. For Steam Cloud Auto-Cloud use
  `%LOCALAPPDATA%\Html2ExeGames\<title>`.
- `-mode full` (~120 MB): one self-contained exe with Electron bundled.
  Use to hand someone a single file that runs anywhere.
  First full/steam build downloads Electron via npm and takes minutes.
- `-mode lite` (CLI default, a few MB): runs in Microsoft WebView2.
  Built into Windows 11; usually present on Windows 10 with Edge.
  Good for playtests and friends. Does NOT run without WebView2 or on
  Steam Deck (Proton) — never ship lite on Steam.
  (The GUI defaults to full; the CLI default is still lite.)

## Common options

```
-name <title>        game name / exe name (default: <title> or folder)
-entry <page.html>   entry page (default: auto-detect)
-width N -height N   window size
-display auto|scroll|fit        overflow handling (default auto)
-window window|maximized|fullscreen
-icon default|preset:<1-12|name>|<path to .ico/.png/.jpg>
-out <folder>        also copy the finished exe here
-lang <code>         UI/log language (see below)
-quiet               suppress logs (JSON result still prints)
```

Run `html2exe-cli icons` for the 12 preset icon names, and
`html2exe-cli help` for the full list. See
[references/cli-reference.md](references/cli-reference.md) for the
complete specification, JSON schema, and troubleshooting.

## Language

The CLI speaks 70 languages (`html2exe-cli languages -json` lists them). It follows the Windows display language by
default. Override with `-lang <code>` (anywhere on the command line,
regional forms like `en-US`/`zh-TW`/`pt-BR` work) or the
`HTML2EXE_LANG` environment variable. Match the user's language when
you relay log messages or recommendations.

Generated games show their few player messages (e.g. "WebView2 runtime
not found") in the language of the PC running the game.

## SmartScreen — explain this to the user

Generated exes (and Html2Exe itself) are **unsigned**. Consequences:

- On the PC that built the game, the exe runs with no warning.
- If players **download** the exe (browser, chat attachment, store
  page), Windows SmartScreen may warn on first launch. The player
  clicks **More info → Run anyway**. This is expected for unsigned
  indie tools; it does not mean the file is malware.
- On PCs with Smart App Control enabled, unsigned apps can be blocked
  outright with no per-file override.
- Signing Html2Exe itself (in preparation) would not sign the games
  it generates: a generated game exe is a new, unsigned file either
  way.

When you hand a built exe to the user for distribution, always mention
the SmartScreen step so their players are not surprised. Suggest
zipping the exe for distribution and including a one-line note
("If Windows warns, choose More info → Run anyway").

## Notes and pitfalls

- Keep the game title stable across rebuilds: save data
  (localStorage) is stored per title under
  `%LOCALAPPDATA%\Html2ExeGames\<title>` in every mode.
- The entry page is auto-detected (`index.html` first, otherwise the
  shallowest `.html`). If the wrong page starts, pass `-entry`.
- Output goes to `dist-exe` next to the CLI unless `-out` is given;
  the JSON `exe` field is the authoritative final path.
- Do not rename the CLI's `_runtime` folder away between builds, or
  the next build re-downloads the toolchain.
- Builds run `go build` / `npm install` under the hood and need
  network access on first use (go.dev / nodejs.org / npm registry).
