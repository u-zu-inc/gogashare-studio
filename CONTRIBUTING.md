# Contributing

Thank you. Small things help: a sentence that reads wrong, a game that does not
convert, a step in the guide that was unclear. English and Japanese are both
fine.

## Report a problem

[Open an issue](https://github.com/u-zu-inc/gogashare-studio/issues/new/choose).
The most useful report has a small game with which it happens again. Do not
attach a game that is not yours to share.

Security problems do not go into an issue: see [SECURITY.md](SECURITY.md).

## Correct a translation

The 70 languages were translated by machine and native speakers have not checked
them yet. There are two ways:

- Without programming: [the translation page](https://gogashare.com/translate.html),
  or "Improve this translation" beside the language list in the program.
- With a pull request: `html2exe/translations/<language>.json` for the converter
  and `studio/web/strings.json` for Studio. Change only what you can judge as a
  native or fluent speaker, and keep placeholders such as `%s` as they are.

## Change the program

1. For anything larger than a fix, open an issue first, so that no work is lost.
2. Build and run the tests with one command: [BUILDING.md](BUILDING.md).
3. Send a pull request that does one thing and says how you tried it.

Things that will not be accepted, because people rely on them:

- telemetry, or sending anything about the user or the game
- a function of the command line or MCP server that publishes, posts or sends
- a download without a fixed version and checksum
- giving web pages access to the PC ([how they are kept apart](studio/docs/SECURITY.md))

A team member reviews each pull request. We are a small team, so an answer can
take some days. Contributions are published under the [MIT License](LICENSE).
