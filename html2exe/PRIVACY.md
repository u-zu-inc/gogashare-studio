# Privacy

Html2Exe runs entirely on your PC.

- **No telemetry.** Html2Exe does not collect usage data, does not
  phone home, and has no analytics or crash reporting. The only
  network access it makes is the downloads listed below, and only
  when a build needs them.
- **First-build downloads.** The first time you build a game,
  Html2Exe downloads portable toolchains into a `_runtime` folder
  next to the app:
  - Go 1.27.5 from `go.dev` (lite mode, and full mode with a custom
    icon)
  - Node.js v24.24.0 from `nodejs.org` (full and Steam mode)
  - In full and Steam mode, `npm ci` then fetches `electron-builder` and
    its parts from the npm registry, and Electron 45.8.2 from GitHub.
  The Go and Node.js downloads are checked against SHA-256 values written
  in the source (`app/core.go`) before use, and every npm package against
  the checksums in `package-lock.json`. No npm package may run an install
  script. npm and electron-builder keep their usual download caches in
  `%LOCALAPPDATA%` (`npm-cache`, `electron`, `electron-builder`).
  Those services see the usual connection metadata (such as your IP
  address) under their own privacy policies. Nothing about you or
  your game is sent.
- **"Improve this translation".** Only when you click it, your browser
  opens a page on gogashare.com. The address carries the language you
  chose and nothing else.
- **Local data only.** Settings are kept locally
  (`%LOCALAPPDATA%\Html2Exe\language.txt` for the UI language).
  Generated games keep their save data (localStorage) locally under
  `%LOCALAPPDATA%\Html2ExeGames\<title>`. Full-mode
  games are unpacked under `%LOCALAPPDATA%\Html2ExeFull\` on first
  launch.
- **Nothing about your PC in the games.** Games are built without folder
  names, so your Windows user name does not end up in them.
- **Generated games.** A game exe produced by Html2Exe serves the
  game files from a local HTTP server bound to your own PC. What the
  game itself does (for example, if the game's own code contacts a
  server) is up to the game's author, not Html2Exe.

Removing Html2Exe is deleting its folder (including `_runtime` and
`dist-exe` if present). It does not install services or drivers.
