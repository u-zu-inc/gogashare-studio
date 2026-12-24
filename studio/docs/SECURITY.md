# How Gogashare Studio keeps web pages away from your PC

Studio shows a website and also has functions that touch your files. The
two are kept apart.

| View | Content | Native functions |
|---|---|---|
| Home, Notices | gogashare.com and the games inside it | none |
| Rail | page inside the program | `switch`, `back` |
| Settings, sign-in help, offline notice | page inside the program | `switch`, `retry`, `setLang`, `setStart`, `openOutput`, `signin`, `signinBrowser`, `signinCode`, `openSite` |
| Html2Exe | page supplied by the bundled `html2exe-cli.exe` | `h2eReady`, `h2eAnalyze`, `h2ePickFolder`, `h2ePickFile`, `h2ePickIcon`, `h2eSetLanguage`, `h2eFixTranslation`, `h2eBuild`, `h2eOpenFolder`, `h2eRun`, and the path of a file you drop |

- The list is `allowed` in `bridge_windows.go`. A name that is not in the
  list of that view is refused, even if the page sends it by hand.
- Website views have web messages switched off in WebView2, get no script
  from Studio, and use a separate browser profile.
- Pages inside the program can never become another page: every navigation
  is cancelled, new windows are refused, and a frame inside them gets no
  bridge.
- `h2eRun` and `h2eOpenFolder` take no path. They open only what the last
  build of this window made.
- Website views stay on `https://gogashare.com` and its subdomains
  (`nav.go`). Other web links go to the default browser. `file:`,
  `javascript:`, `data:`, custom schemes and addresses with a user name in
  them are refused.
- The converter is started only from Studio's own folder, never from PATH,
  and ends with Studio.
- The command line and MCP server have no function that publishes, posts or
  sends. Adding one needs a separate step in which a person approves it.
- Studio has no update check, no telemetry and holds no tokens. The
  Gogashare sign-in is kept by the browser profile, as in any browser.

Report a problem privately to gogashare@u-zu.co.jp rather than in a public
issue.
