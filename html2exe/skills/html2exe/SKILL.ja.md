---
name: html2exe
description: HTML5ゲーム（フォルダ／単体.html／.zip）を、ダブルクリックで遊べる単体のWindows exeに変換するHtml2Exe CLIの使い方。ユーザーが「HTMLゲームをexe化して」「ウェブゲームをWindows向けに配布したい」と頼んだときに使う。70言語対応。
---

# Html2Exe — HTMLゲームをWindows exe化（日本語版）

Html2ExeはHTML5ゲームを単体のWindows `.exe` に変換します。遊ぶ側は
ダブルクリックだけ（インストール不要）。このskillはエージェント・
スクリプト向けの `html2exe-cli.exe`（JSON出力・終了コード安定）を
操作するためのものです。英語版は [SKILL.md](SKILL.md)、詳細仕様は
[references/cli-reference.md](references/cli-reference.md) を参照。

## 前提

- Windows x64、`html2exe-cli.exe` が使えること。通常はGUI版
  `Html2Exe.exe` と同じフォルダにあり、`_runtime` と `dist-exe` を
  共有します。テンプレートとアイコンは埋め込み済みなので単体でも動きます。
- CLIの場所は次の順で探す: 環境変数 `HTML2EXE_CLI` → PATH上の
  `html2exe-cli` → GUI版と同じフォルダ。不明ならユーザーに確認。
- 初回ビルド時はポータブル版Go（約70MB、軽量版）／Node.js
  （約30MB、完全版）をCLI隣の `_runtime` へ自動ダウンロードします。
  管理者権限不要。初回は数分かかることを事前に伝えること。

## skillの導入

`html2exe` フォルダをエージェントのskills置き場へコピーします。

- Claude Code: `~/.claude/skills/html2exe/`（またはプロジェクト内 `.claude/skills/`）
- Codex: `~/.codex/skills/html2exe/`
- その他: そのエージェントが `SKILL.md` を読む場所

CLI exe自体はskill zipに**含めていません**（約10MBで更新頻度が違う
ため）。CLIは現行のHtml2Exeリリース（GitHub Releases）から使うこと。

## 基本手順

1. （任意）推奨設定の確認:
   `html2exe-cli analyze <フォルダ|.html|.zip> -json`
2. ビルドは必ず `-json` 付きで:
   `html2exe-cli build <フォルダ|.html|.zip> -json`
   成功: `{"ok":true,"exe":"<パス>","bytes":12345,"mode":"lite",...}`
   失敗: `{"ok":false,"error":"..."}`、終了コード1（使い方エラーは2）。
3. 完成exeのパスとサイズを報告し、配布する場合は下のSmartScreen
   注意も伝える。

HTML分析でタイトル・開始ページ・サイズ・表示モード・ファビコンが
自動適用されます。明示フラグが常に優先。無効化は `-no-analyze`。

## Steam版・完全版・軽量版

- `-mode steam`: Electronアプリ一式をフォルダ
  （`dist-exe/<タイトル>_steam/`）で出します。**Steamで売るなら推奨**。
  自己展開がなく、SteamPipeのデポにそのまま載せられ、Proton／
  Steam Deckでも動きます。JSONには `"folder":...` が付き、`exe` は
  フォルダ内の起動exe、`bytes` はフォルダ合計サイズです。
  Steamworks連携（実績・クラウドセーブAPI・オーバーレイ作り込み）は
  含まれません。Steam CloudのAuto-Cloudには
  `%LOCALAPPDATA%\Html2ExeGames\<タイトル>` を指定してください。
- `-mode full`（約120MB）: Electron同梱の単体exe。1ファイルで渡す用。
  初回はnpm経由で数分かかります。
- `-mode lite`（CLI既定・数MB）: Microsoft WebView2で動作。
  Windows 11標準、Windows 10でもEdgeがあれば通常あります。
  試遊・友達に渡す用。WebView2が無いPCとSteam Deck（Proton）では
  動かないため、Steamへは出さないでください。
  （GUIの既定はfull、CLIの既定はliteのままです）

## 主なオプション

```
-name <タイトル>     ゲーム名・exe名（既定: <title>かフォルダ名）
-entry <ページ.html> 開始ページ（既定: 自動検出）
-width N -height N   ウィンドウサイズ
-display auto|scroll|fit
-window window|maximized|fullscreen
-icon default|preset:<1-12|名前>|<.ico/.png/.jpgのパス>
-out <フォルダ>      完成exeのコピー先
-lang <コード>       表示言語（下記）
-quiet               ログ抑制（JSON結果は出る）
```

プリセット一覧は `html2exe-cli icons`、全オプションは
`html2exe-cli help`。

## 言語

70言語対応（一覧は `html2exe-cli languages -json`）。
既定はWindowsの表示言語。`-lang <コード>`（コマンドラインのどこでも可、
`en-US`/`zh-TW`/`pt-BR`等の地域付きも可）または環境変数
`HTML2EXE_LANG` で上書きできます。ログや推奨文を利用者へ伝えるときは
利用者の言語に合わせること。生成したゲームの案内文（WebView2未検出等）は
遊ぶPCの表示言語で出ます。

## SmartScreen — 利用者へ必ず説明すること

生成exeもHtml2Exe自体も**無署名**です。

- 作ったPCでそのまま起動する分には警告は出ません。
- ダウンロード配布すると、初回起動時にSmartScreen警告が出ることが
  あります。遊ぶ側は「詳細情報」→「実行」で進めます。無署名の
  インディーツールでは通常の挙動で、マルウェアという意味ではありません。
- Smart App ControlがオンのPCでは、無署名アプリが個別例外なしに
  ブロックされることがあります。
- Html2Exe本体の署名（準備中）が済んでも、生成したゲームexeは
  別ファイルで無署名のままです。

配布用にexeを渡すときは、SmartScreenの手順を必ず添えること。
zip配布＋「警告が出たら詳細情報→実行」の一文同梱がおすすめです。

## 注意点

- ゲーム名（タイトル）は作り直しても固定すること。セーブデータは
  軽量版では `%LOCALAPPDATA%\Html2ExeGames\<タイトル>` に保持されます。
- 開始ページは自動検出（`index.html`優先、無ければ一番浅い`.html`）。
  違うページが開く場合は `-entry` で指定。
- 出力先は既定でCLI隣の `dist-exe`。`-out` 指定時もJSONの `exe` が
  最終パスです。
- `_runtime` を消すと次回ビルドで道具を再ダウンロードします。
- 初回ビルドはネットワークが必要です（go.dev / nodejs.org / npm）。
