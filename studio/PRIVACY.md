# Privacy

- **No telemetry.** Gogashare Studio does not collect or send usage data,
  and has no crash reporting or update check.
- **The website is the website.** Home and Notices show gogashare.com,
  which sees what it sees from any browser, under its own privacy policy.
  The browser identification ends in `GogashareStudio/<version>`, so the
  site can tell the app from a browser.
- **Your game stays on your PC.** Conversion happens locally. The first
  build downloads tools; see the [Html2Exe privacy page](../html2exe/PRIVACY.md).
- **What is kept, and where.** `%APPDATA%\GogashareStudio\settings.json`
  holds the language, start screen and window position.
  `%LOCALAPPDATA%\GogashareStudio\WebView2` holds the browser data,
  including your Gogashare sign-in.

- **With the installer** Studio is in `%LOCALAPPDATA%\Programs\GogashareStudio`,
  the downloaded build tools in `%LOCALAPPDATA%\GogashareStudio\Tools`, and
  finished games in `%USERPROFILE%\Html2Exe`. Uninstalling removes the first
  two. Your games, settings and sign-in stay.
- **As a Microsoft Store package** (not published yet) settings, sign-in and
  build tools are in the package's own folder under `%LOCALAPPDATA%\Packages`,
  and Windows removes them with the app. Finished games in
  `%USERPROFILE%\Html2Exe` stay.

To remove everything, uninstall Studio or delete its folder, then delete
`%APPDATA%\GogashareStudio` and `%LOCALAPPDATA%\GogashareStudio`.
