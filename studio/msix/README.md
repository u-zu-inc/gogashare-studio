# Microsoft Store package (MSIX)

Not in the Store yet. This folder makes the package that would go there.

## Build

```
python tools/build_release.py --version 0.1.3
python tools/build_msix.py --version 0.1.3 --sdk DIR
```

`DIR` holds `makeappx.exe` and `makepri.exe`: from the Windows SDK, or from
`bin/<version>/x64` of the NuGet package `Microsoft.Windows.SDK.BuildTools`.
Result: `dist/GogashareStudio-<version>-store-unsigned.msix`. It stays
unsigned, the Store signs it after its review.

## The three identity values

`identity.json` is the only place. In Partner Center open the app, then
Product management > Product identity, and copy:

| Partner Center | `identity.json` |
|---|---|
| Package/Identity/Name | `Name` |
| Package/Identity/Publisher (starts with `CN=`) | `Publisher` |
| Package/Properties/PublisherDisplayName | `PublisherDisplayName` |

The values in the file now are only for tests.

## Version

The Store takes no version that starts with 0 and keeps the fourth number for
itself. The script adds 1 to the first number and puts 0 at the end:

| Studio | Package |
|---|---|
| 0.1.3 | 1.1.3.0 |
| 0.2.0 | 1.2.0.0 |
| 1.0.0 | 2.0.0.0 |

## What it may do

| Declared | Why |
|---|---|
| `internetClient` | shows gogashare.com and downloads the build tools |
| `runFullTrust` | Studio is a Win32 program: it starts the converter and the build tools, and writes the finished game to the folder of the user |

Files are reached with the rights of the user, so `broadFileSystemAccess` is
not declared.

## WebView2

Part of Windows 11. The manifest names it as an optional dependency, which App
Installer can use to add it. If it is missing at the start, Studio says so and
opens Microsoft's download page; it does not start without it.

## Command line and MCP

`gogashare-studio-cli.exe` is in the package with an app execution alias. After
the installation `gogashare-studio-cli` works in any terminal, and an AI agent
can start it by that name (`"command": "gogashare-studio-cli.exe", "args": ["mcp"]`).

## Where files go

| What | Where | After uninstalling |
|---|---|---|
| Program | `C:\Program Files\WindowsApps\...` (read only) | removed |
| Settings, sign-in, browser data | `%LOCALAPPDATA%\Packages\<package>\LocalCache` | removed |
| Downloaded build tools and their caches | same | removed |
| Finished games | `%USERPROFILE%\Html2Exe` | stay |
| Saves of games you made and played | `%LOCALAPPDATA%\Html2ExeGames`, `Html2ExeFull` | stay |

## Try it on a PC

`--sign THUMBPRINT` signs a copy with a certificate of your own. Its subject
must be the `Publisher` of `identity.json`, and the PC has to trust it (Local
Machine > Trusted People, administrator rights). Remove the certificate
afterwards: as long as it is there, the PC trusts everything signed with it.
