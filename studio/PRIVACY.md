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

To remove everything, delete Studio's folder and the two folders above.
