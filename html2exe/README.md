# Html2Exe by Gogashare — Turn HTML games into a Windows exe

Html2Exe converts an HTML5 game (folder / single `.html` / `.zip`) into a
single Windows `.exe` that anyone can play with a double-click.
No installer, no extra files.

**Global edition:** the app, the CLI, and the generated game players all
speak **70 languages**:
Japanese, English, Simplified Chinese, Traditional Chinese, Korean,
Spanish, Portuguese, French, German, Russian, Indonesian, Vietnamese,
Thai, Turkish, Arabic, Hindi, Afrikaans, Albanian, Amharic, Armenian,
Azerbaijani, Basque, Belarusian, Bengali, Bulgarian, Burmese, Catalan,
Croatian, Czech, Danish, Dutch, Estonian, Filipino, Finnish, Galician,
Georgian, Greek, Gujarati, Hebrew, Hungarian, Icelandic, Italian,
Kannada, Kazakh, Khmer, Lao, Latvian, Lithuanian, Macedonian, Malay,
Malayalam, Marathi, Mongolian, Nepali, Norwegian, Persian, Polish,
Punjabi, Romanian, Serbian, Sinhala, Slovak, Slovenian, Swahili,
Swedish, Tamil, Telugu, Ukrainian, Urdu, Uzbek.
The translations are machine-made and not yet checked by native speakers;
corrections are welcome. Command-line help is translated for the first 16 only.

## Download

Release builds are published on this repository's **GitHub Releases**
page: download `Html2Exe-<version>-windows-amd64.zip`, unzip it, and run
`Html2Exe.exe` (GUI) or `html2exe-cli.exe` (CLI). The AI-agent skill
package (`html2exe-skill.zip`) is attached to the same release.
SHA-256 checksums are in `SHA256SUMS.txt` on the release page. Releases after
0.1.0 also carry a [proof of where they were built](../CODE_SIGNING_POLICY.md#proof-of-where-a-file-was-built).

Html2Exe is free and open source. If it saved you time, a pay-what-you-want
contribution is welcome (details to be announced).

> Made a game with Html2Exe? [Gogashare](https://gogashare.com/) is a
> place to share work-in-progress games with other creators and get
> feedback while you iterate.

## Quick start (GUI)

1. Run `Html2Exe.exe`.
2. Drag & drop your game folder (or `.html` / `.zip`) onto the window,
   or choose it with the buttons.
3. Check the settings and press **Build exe**.
4. The finished exe appears in the `dist-exe` folder next to the app.

The first build downloads portable Go (and Node.js for full/steam mode) into a
local `_runtime` folder. No admin rights needed; later builds are fast.

## Modes

- **Steam (folder):** the Electron app as a folder
  (`dist-exe/<title>_steam/`), ready to upload as a SteamPipe depot.
  This is the recommended form for selling on Steam: no
  self-extraction, and it also runs under Proton / Steam Deck.
  Set the launch executable (`<title>.exe` inside the folder) in
  Steamworks. Steamworks features (achievements, Steam Cloud API,
  overlay integration) are not included; for Steam Cloud Auto-Cloud,
  point it at `%LOCALAPPDATA%\Html2ExeGames\<title>`.
- **Full (GUI default, about 170 MB):** one self-contained exe with
  Electron bundled, so it runs anywhere with just a double-click.
  Good for handing a single file to someone.
- **Lite (a few MB):** the game runs in Microsoft WebView2
  (built into Windows 11; usually present on Windows 10 with Edge).
  Good for playtests and friends. It does not run on PCs without
  WebView2, or on Steam Deck (Proton) — do not ship Lite on Steam.

## Language

- The UI language follows your Windows display language automatically.
  Unsupported languages fall back to English.
- GUI: pick a language in the selector at the top right. It is saved to
  `%LOCALAPPDATA%\Html2Exe\language.txt` and applies at once, no restart needed.
- CLI: pass `-lang <code>` anywhere, or set `HTML2EXE_LANG`.
  `html2exe-cli languages` lists all 70 codes
  (regional forms like `en-US`, `zh-TW`, `pt-BR` also work).
- Generated games show their few player messages (e.g. missing WebView2)
  in the language of the PC running the game, not the builder's PC.

## CLI (for AI agents and scripts)

`html2exe-cli.exe` lives next to `Html2Exe.exe` and shares `_runtime`
and `dist-exe` with it.

```
html2exe-cli [-lang <code>] build <folder|.html|.zip> [options]
html2exe-cli analyze <input> [-json]
html2exe-cli icons
html2exe-cli version
```

Build options: `-name`, `-entry`, `-width`, `-height`,
`-mode lite|full|steam`, `-display auto|scroll|fit`,
`-window window|maximized|fullscreen`,
`-icon default|preset:<number|name>|<path>`, `-out <folder>`,
`-no-analyze`, `-json`, `-quiet`.
Exit codes: 0 success, 1 failure, 2 usage error.
With `-json`, success prints
`{"ok":true,"exe":...,"bytes":...,"mode":...,...}` (steam mode adds
`"folder":...`, with `exe` pointing at the launch exe inside and
`bytes` the folder's total size) and failure prints
`{"ok":false,"error":...}`.

An agent skill package (`html2exe-skill.zip`) with full CLI guidance for
AI coding agents is distributed alongside this app.

## SmartScreen warning

Html2Exe is not code-signed yet (see
[CODE_SIGNING_POLICY.md](../CODE_SIGNING_POLICY.md)), so Windows
SmartScreen may warn on first launch when the file was downloaded:
choose **More info → Run anyway**. Games you generate are also
unsigned, so the same applies when you distribute them by download
(games run on the PC that built them do not warn). On PCs with Smart
App Control enabled, unsigned apps can be blocked outright. If you
distribute a game, tell your players about the SmartScreen step in
advance.

## Notes

- Save data (localStorage / IndexedDB) is kept per game title under
  `%LOCALAPPDATA%\Html2ExeGames\<title>` in every mode — keep the
  title stable across rebuilds to keep saves. This is also the path
  to give Steam Cloud Auto-Cloud.
- Entry page is auto-detected (`index.html` first, otherwise the
  shallowest `.html`); override with the entry field / `-entry`.
- Window size defaults to your screen; HTML analysis suggests a size,
  title, entry page, and favicon icon when it can detect them.

## License

MIT License — see [LICENSE](LICENSE). Games you build with Html2Exe are yours: sell them commercially, no royalty and no credit to Html2Exe needed. The licenses of the parts inside a game travel with it: leave the `LICENSE*` files of a Steam folder in place (Full keeps them inside; a Lite game shows them with `<game>.exe --licenses`). Please do not present modified versions as the official Html2Exe by Gogashare. Third-party components are
listed in [NOTICE](NOTICE), their license texts are in `THIRD-PARTY-LICENSES.txt`. Privacy: [PRIVACY.md](PRIVACY.md)
(no telemetry). Building from source: [BUILDING.md](BUILDING.md).
