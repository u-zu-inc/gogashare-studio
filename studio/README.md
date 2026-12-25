# Gogashare Studio

A workshop that turns HTML games into a Steam folder or a Windows exe.
It puts the converter, [Html2Exe](../html2exe/README.md), and
[Gogashare](https://gogashare.com/), a place to show unfinished games
and get feedback, into one window. Free and open source (MIT).

## Start

1. Installer: open `GogashareStudio-<version>-Setup.exe` and press OK.
   Studio starts, and is in the Start menu from then on. No administrator
   rights needed.
2. Or without installing: unzip, keep all files of the zip in one folder and
   open `GogashareStudio.exe`.
3. Choose Html2Exe on the left and drop your game folder (or `.html`,
   `.zip`).
4. Pick an output and press the build button. The first build downloads
   the tools it needs and takes a few minutes.

| Output | Use it for | Typical size |
|---|---|---|
| Steam | Selling on Steam. A folder, ready for a depot | about 375 MB |
| Full (default) | Handing over one file that runs on any Windows PC | about 170 MB |
| Lite | Playtests. Needs WebView2, does not run on Steam Deck | about 7 MB |

Finished games are in `dist-exe` in the same folder, or in the folder
`Html2Exe` of your user folder if you used the installer. The games are yours: sell them freely, no royalty, no credit to
us needed. In a Steam folder, leave the `LICENSE*` files in place: they
belong to the parts inside.

## Screens

- **Home**: gogashare.com. Links to other sites open in your browser.
- **Html2Exe**: the converter. Opens without a network, too.
- **Notices**: My page on Gogashare, with the feedback you received.
  There are no Windows desktop notifications yet.
- **Settings**: language, start screen, how to sign in, versions.
  70 languages. The translations are machine-made and not yet checked by
  native speakers.

Google and GitHub sign-in pages do not open inside the app. Sign in with
your browser, get a 6-digit code on My page and enter it in the app (see
Settings).

## Requirements

Windows 10 or 11 (64-bit) with the Microsoft Edge WebView2 Runtime, which
is part of Windows 11. If it is missing, the app tells you where to get it.

The app is not signed yet, so Windows may warn at the first start after a
download: choose More info, then Run anyway.

## For AI agents and scripts

`gogashare-studio-cli.exe` offers the same conversion as commands and as
an MCP server. See the [skill](skills/gogashare-studio/SKILL.md).

## More

[Security](docs/SECURITY.md), [Privacy](PRIVACY.md), [Notice](NOTICE),
[Building](../BUILDING.md)
