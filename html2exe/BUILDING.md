# Building Html2Exe

Requires Go 1.22+ and Python 3. All builds are Windows x64
cross-builds (`CGO_ENABLED=0`) and work from Linux, macOS, and
Windows.

## Release build (one command)

```
python3 tools/build_release.py --version 1.2.3
```

This is the same entry point GitHub Actions uses
(`.github/workflows/build.yml`), and it does everything in order:

1. Builds the full-mode stub from `app/assets/stub-src/` and places
   it at `app/assets/stub.exe` (embedded into the app via
   `//go:embed assets`; the binary itself is git-ignored).
2. Runs the i18n tests (`go test ./i18n/`) and `go vet` for both the
   GUI and CLI (`-tags cli`) build configurations.
3. Generates Windows version resources (`app/resource.syso`, removed
   again after the build) from `app/versioninfo.gui.json` /
   `app/versioninfo.cli.json` with goversioninfo (pinned in
   `app/go.mod`), stamping product name, company, file/product
   version, icon, and (GUI only) the application manifest. GUI and
   CLI get separate resources, so each exe carries its own
   `FileDescription` / `OriginalFilename`.
4. Cross-builds `dist/Html2Exe.exe` (GUI) and
   `dist/html2exe-cli.exe` (CLI), injecting the version into the
   binary with `-ldflags "-X main.version=<version>"`
   (`html2exe-cli version` prints it).
5. Packages `dist/Html2Exe-<version>-windows-amd64.zip` (both exes +
   READMEs + LICENSE + NOTICE), `dist/html2exe-skill.zip`, and
   `dist/SHA256SUMS.txt`.

Without `--version` it is a development build: version string `dev`,
numeric file version `0.0.0.0`, zip named
`Html2Exe-dev-windows-amd64.zip`.

### Versioning

Releases use SemVer tags: `vMAJOR.MINOR.PATCH` (e.g. `v1.2.3`).
Pushing such a tag runs the workflow, which passes the tag to
`build_release.py --version` and attaches the zips and
`SHA256SUMS.txt` to a GitHub Release. The Windows numeric file
version is `MAJOR.MINOR.PATCH.0`; the product-version string is
`MAJOR.MINOR.PATCH`.

The build does not depend on specific GUI source file names: the GUI
and CLI are the two build configurations of the `app` package
(default and `-tags cli`), so the GUI implementation can be replaced
without changing the workflow or the version-resource step, as long
as those two configurations and `app/icon.ico` / `app/app.manifest`
remain.

## Regenerating locale tables (only after editing strings)

UI strings live in `tools/strings_base.json` (en/ja) and
`translations/<code>.json` (the other 68 languages). After editing:

```
python3 tools/gen_locales.py
```

This regenerates `app/i18n/locales.go`, the player tables in
`app/assets/template-go/i18n.go` and `app/assets/stub-src/i18n.go`,
and injects the Electron table into `app/assets/template-full/main.js`.
The generator validates key completeness and placeholders.

## Manual steps (what the script does, for reference)

Stub:

```
mkdir /tmp/stub-build
cp app/assets/stub-src/main.go app/assets/stub-src/i18n.go /tmp/stub-build/
cp app/assets/stub-src/gomod.txt /tmp/stub-build/go.mod
cd /tmp/stub-build
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -buildvcs=false \
  -ldflags "-H windowsgui -s -w" -o <repo>/app/assets/stub.exe .
```

Test and vet (note: `go vet ./...` also picks up
`assets/template-go`, which needs a game embedded, so vet the two
packages explicitly):

```
cd app
go test ./i18n/
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go vet . ./i18n/
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go vet -tags cli . ./i18n/
```

GUI and CLI (generate `resource.syso` first for icon + version
metadata; without it the exes still build, just without them):

```
cd app
go run github.com/josephspurrier/goversioninfo/cmd/goversioninfo \
  -64 -o resource.syso versioninfo.gui.json
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -buildvcs=false \
  -ldflags "-H windowsgui -s -w" -o ../dist/Html2Exe.exe .
go run github.com/josephspurrier/goversioninfo/cmd/goversioninfo \
  -64 -o resource.syso versioninfo.cli.json
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -tags cli \
  -buildvcs=false -ldflags "-s -w" -o ../dist/html2exe-cli.exe .
rm resource.syso
```

## GUI implementation note

The GUI (`app/gui.go` + `app/gui_win32.go` + embedded `app/ui.html`)
is a WebView2 window; there is no widget toolkit dependency.
A dropped file's path comes from WebView2 itself
(postMessageWithAdditionalObjects), because HTML5 drop events do not
expose it and window messages do not reach this program. The CLI is unchanged
apart from `-mode steam` (Electron folder output for SteamPipe).
