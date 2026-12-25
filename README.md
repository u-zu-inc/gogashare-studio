# Gogashare Studio and Html2Exe

Turn an HTML game into a Windows exe or a Steam folder, on your own PC.
Free and open source (MIT), 70 languages. [日本語](studio/README.ja.md)

![Gogashare Studio with a game chosen and the three outputs to pick from](docs/screenshots/studio-html2exe.png)

- **Drop a folder, an `.html` or a `.zip`**, press one button, get a program
  that starts with a double-click
- **Three outputs**: a folder for Steam, one exe that runs on any Windows PC,
  or a small one (about 7 MB) for playtests
- **Your game stays on your PC.** No account, no telemetry, no royalty, no
  credit to us needed
- **For scripts and AI agents**: the same conversion as a command and as an
  MCP server
- **Show an unfinished game and get feedback** on
  [Gogashare](https://gogashare.com/), in the same window if you like

| Finished | Gogashare in the same window |
|---|---|
| ![The finished exe with buttons to play it or open its folder](docs/screenshots/studio-finished.png) | ![The Gogashare site inside Studio](docs/screenshots/studio-home.png) |

## Download

From the [latest release](https://github.com/u-zu-inc/gogashare-studio/releases/latest),
for Windows 10 and 11 (64-bit):

| File | What it is |
|---|---|
| `GogashareStudio-<version>-Setup.exe` | **Gogashare Studio**, with an installer. No administrator rights needed. [Guide](studio/README.md) |
| `GogashareStudio-<version>-windows-amd64.zip` | the same without installing |
| `Html2Exe-<version>-windows-amd64.zip` | **Html2Exe** alone, only the converter. [Guide](html2exe/README.md), [日本語](html2exe/README.ja.md) |

The first build downloads the tools it needs (Go, Node.js, Electron) from their
official sites and takes a few minutes. [What is downloaded](html2exe/PRIVACY.md).

## The Windows warning

The downloads have no Windows signature yet, so Windows may show "Windows
protected your PC" at the first start. If the file came from the release page
above, choose **More info**, then **Run anyway**. You can compare it with
`SHA256SUMS.txt` first, or check the
[proof of where it was built](CODE_SIGNING_POLICY.md#proof-of-where-a-file-was-built).

The games you make are your own programs and are not signed by us. Windows may
warn the people you send them to in the same way, whatever version of Studio you
use.

[Code signing policy](CODE_SIGNING_POLICY.md)

## Help make it better

- [Report a problem or suggest something](https://github.com/u-zu-inc/gogashare-studio/issues/new/choose)
- [Correct a translation](https://gogashare.com/translate.html), no programming needed
- [Contributing](CONTRIBUTING.md), [Building](BUILDING.md)
- Security problems: [please report them privately](SECURITY.md)
