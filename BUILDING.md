# Building

Needs Go 1.26 or later and Python 3.10 or later. One command makes every
release file in `dist/`:

```
python tools/build_release.py --version 1.2.3
```

It builds Html2Exe with its own script (`html2exe/BUILDING.md`), runs the
tests, builds Studio and its command line, and makes the installer
(`studio/setup`), the four zips and `SHA256SUMS.txt`. The tests of the Windows programs run only on Windows; the
build itself also works on Linux and macOS.

The same source, Go version and version number give the same files. GitHub
Actions uses the Go version written in `.github/workflows/build.yml`.

The parts can be released apart: `--html2exe-version 1.2.0` keeps Html2Exe at
an older number while Studio moves on.

## Try it while developing

```
cd studio
go build -o ../dist/GogashareStudio.exe .
go build -tags cli -o ../dist/gogashare-studio-cli.exe .
```

Studio looks for `html2exe-cli.exe` only in its own folder, so copy it there.
