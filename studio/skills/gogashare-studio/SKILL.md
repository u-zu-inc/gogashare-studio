---
name: gogashare-studio
description: Turn a local HTML5 game (folder, .html or .zip) into a Windows exe or a Steam-ready folder with the Gogashare Studio CLI or MCP server. Use when the user has Gogashare Studio and wants to package, test or prepare a web game for Windows or Steam.
---

# Gogashare Studio

`gogashare-studio-cli.exe` sits in the Gogashare Studio folder, next to
`html2exe-cli.exe`, which does the work. Both must stay in that folder.
Windows x64 only. If you do not know the folder, ask the user.

Nothing here publishes or sends anything. If the user wants to put the
game on Gogashare, point them to https://gogashare.com/ and let them do it.

## Command line

```
gogashare-studio-cli version -json
gogashare-studio-cli analyze <folder|.html|.zip> -json
gogashare-studio-cli build <folder|.html|.zip> -mode steam -json
gogashare-studio-cli icons -json
```

1. `analyze` first. Check `recommendation.title` and the start page with the
   user if they look wrong.
2. `build` with `-json`. The result is one line on standard output;
   progress lines go to standard error.
   - success: `{"ok":true,"exe":"...","mode":"steam","folder":"...","bytes":...}`
   - failure: `{"ok":false,"error":"..."}`
3. Tell the user the path in `exe` (or `folder`), and that Windows may warn
   about an unsigned exe after a download (More info, then Run anyway).

Options of `build`: `-name`, `-entry`, `-width`, `-height`,
`-display auto|scroll|fit`, `-window window|maximized|fullscreen`,
`-icon default|preset:1-12|file`, `-out folder`, `-lang code`, `-quiet`,
`-no-analyze`. They may come before or after the game.

| `-mode` | Use | Size |
|---|---|---|
| `full` (default here) | one file to hand over | about 170 MB |
| `steam` | folder for a SteamPipe depot, also for Steam Deck | about 375 MB |
| `lite` | quick playtest; needs WebView2, not for Steam or Steam Deck | about 7 MB |

`html2exe-cli` used directly defaults to `lite`. Pass `-mode` to be sure.

Exit codes: 0 ok, 1 failed, 2 wrong command line, 3 `html2exe-cli.exe`
missing.

## MCP

Standard input/output server:

```json
{"mcpServers":{"gogashare-studio":{
  "command":"C:\\path\\to\\GogashareStudio\\gogashare-studio-cli.exe",
  "args":["mcp"]}}}
```

Tools: `studio_version`, `studio_analyze`, `studio_icons`, `studio_build`.
Paths must be absolute. The first build can take several minutes: use a
long timeout. Progress notifications are sent when the client asks for them.

## When it fails

| Sign | Do this |
|---|---|
| exit code 3 | Unzip the release again and keep all files together |
| download error on the first build | Needs go.dev (lite) or nodejs.org and registry.npmjs.org (full, steam). Check the network, run again |
| "SHA-256" error | A download was changed or cut off. Run again; if it repeats, stop and tell the user |
| the exe cannot be written | The old game is still running. Close it, build again |
| wrong page starts | Pass `-entry page.html` |
| players lost their save | The name changed. Saves belong to the name: build with the same `-name` |
