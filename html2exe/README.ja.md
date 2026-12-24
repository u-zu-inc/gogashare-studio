# Html2Exe by Gogashare — HTMLゲームを Windows exe 化

HTML5ゲーム（フォルダ / 単体 `.html` / `.zip`）を、ダブルクリックで
遊べる単体の Windows `.exe` に変換します。インストール不要です。

**グローバル版:** アプリ本体・CLI・生成されるゲーム側の表示まで
**70言語**に対応しています（一覧は `html2exe-cli languages`）。
翻訳は機械的に作成したもので、母語話者の確認はまだ受けていません。
コマンドラインの説明文は最初の16言語だけ翻訳しています。

## ダウンロード

配布ビルドはこのリポジトリの **GitHub Releases** で公開します。
`Html2Exe-<version>-windows-amd64.zip` をダウンロードして展開し、
`Html2Exe.exe`（GUI）または `html2exe-cli.exe`（CLI）を実行してください。
AIエージェント向け skill パッケージ（`html2exe-skill.zip`）も同じ
リリースに添付します。SHA-256チェックサムはリリースページの
`SHA256SUMS.txt` にあります。0.1.0より後の版には、このリポジトリから
GitHub上で作られたことの[証明](../CODE_SIGNING_POLICY.md#proof-of-where-a-file-was-built)も付きます。

Html2Exeは無料・オープンソースです。役に立ったら任意課金（pay what
you want）での応援も歓迎します（詳細は追って案内します）。

> Html2Exeでゲームを作ったら、作りかけのゲームを作り手どうしで
> 遊び合い、感想をもらいながら直していける場所
> [Gogashare](https://gogashare.com/) もどうぞ。

## 使い方（GUI）

1. `Html2Exe.exe` を起動
2. ゲームフォルダ（または `.html` / `.zip`）をウィンドウへ
   ドラッグ＆ドロップ、またはボタンで選択
3. 設定を確認して「exe を作る」
4. 完成した exe はアプリと同じ場所の `dist-exe` フォルダに入ります

初回ビルド時だけ、ポータブル版Go（完全版・Steam版ではNode.jsも）を `_runtime`
へ自動ダウンロードします。管理者権限は不要で、2回目以降は速くなります。

## 方式

- **Steam版（フォルダ）:** Electronアプリ一式をフォルダ
  （`dist-exe/<タイトル>_steam/`）で出します。Steamで売るなら
  この形が推奨です。自己展開がなく、SteamPipeのデポにそのまま
  載せられ、Proton／Steam Deckでも動きます。Steamworksで
  フォルダ内の起動exe（`<タイトル>.exe`）を指定してください。
  Steamworks連携（実績・クラウドセーブAPI・オーバーレイ作り込み）は
  含まれません。Steam CloudのAuto-Cloudには
  `%LOCALAPPDATA%\Html2ExeGames\<タイトル>` を指定してください。
- **完全版（GUI既定・約170MB）:** Electron同梱の単体exeで、
  環境依存なくダブルクリックだけで動きます。1ファイルで渡す用です。
- **軽量版（数MB）:** Microsoft WebView2で動きます（Windows 11標準、
  Windows 10でもEdgeがあれば通常あります）。試遊・友達に渡す用です。
  WebView2が無いPCとSteam Deck（Proton）では動かないため、
  Steamへは出さないでください。

## 言語

- 表示言語はWindowsの表示言語を自動検出します。非対応言語は英語です。
- GUI: 右上の言語セレクタで変更できます。
  `%LOCALAPPDATA%\Html2Exe\language.txt` に保存され、画面はその場で切り替わります（再起動は不要です）。
- CLI: `-lang <コード>`（どこに書いても可）または環境変数
  `HTML2EXE_LANG`。コードは70個で、
  `html2exe-cli languages` で一覧が出ます
  （`en-US`、`zh-TW`、`pt-BR` のような地域付き表記も可）。
- 生成したゲームの案内文（WebView2未検出など）は、作ったPCではなく
  遊ぶPCの表示言語で出ます。

## CLI（AIエージェント・スクリプト向け）

`html2exe-cli.exe` は `Html2Exe.exe` と同じフォルダで使い、
`_runtime` と `dist-exe` を共有します。

```
html2exe-cli [-lang <コード>] build <フォルダ|.html|.zip> [オプション]
html2exe-cli analyze <入力> [-json]
html2exe-cli icons
html2exe-cli version
```

オプション: `-name`、`-entry`、`-width`、`-height`、
`-mode lite|full|steam`、`-display auto|scroll|fit`、
`-window window|maximized|fullscreen`、
`-icon default|preset:<番号|名前>|<パス>`、`-out <フォルダ>`、
`-no-analyze`、`-json`、`-quiet`。
終了コード: 0=成功、1=失敗、2=使い方エラー。
`-json` 成功時は `{"ok":true,"exe":...,"bytes":...,"mode":...}`
（steamでは `"folder":...` が付き、`exe` はフォルダ内の起動exe、
`bytes` はフォルダ合計サイズ）、失敗時は `{"ok":false,"error":...}` を出力します。

AIエージェント向けの skill パッケージ（`html2exe-skill.zip`）も
同梱配布しています。

## SmartScreen警告について

Html2Exeはまだコード署名されていません（署名はまだ申請していません。
[CODE_SIGNING_POLICY.md](../CODE_SIGNING_POLICY.md) 参照）。そのため
ダウンロード経由で入手した場合は初回起動時にSmartScreen警告が
出ることがあります →「詳細情報」→「実行」。生成したゲームも
無署名なので、ダウンロード配布した場合も同様です（作ったPCで
そのまま起動する分には出ません）。Smart App ControlがオンのPCでは
無署名アプリがブロックされることがあります。ゲームを配布するときは、
遊ぶ側へSmartScreenの手順を事前に伝えてください。

## 補足

- セーブデータ（localStorage / IndexedDB）は、どの方式でもタイトルごとに
  `%LOCALAPPDATA%\Html2ExeGames\<タイトル>` に保持されます。
  作り直してもタイトルを固定すれば引き継がれます。
  Steam CloudのAuto-Cloudに指定するのもこのパスです。
- 開始ページは自動検出（`index.html` 優先、無ければ一番浅い `.html`）。
  開始ページ欄 / `-entry` で指定もできます。
- ウィンドウサイズの既定は画面に合わせた大きさで、HTML分析から
  サイズ・タイトル・開始ページ・ファビコンの推奨が入ります。

## ライセンス

MITライセンス（[LICENSE](LICENSE)）。Html2Exeで作ったゲームは作者のもので、商用販売も自由です。ロイヤリティも、Html2Exeのクレジット表記も不要です。ゲームに入る部品のライセンス文は、ゲームと一緒に配られます。Steam用フォルダの `LICENSE` で始まるファイルは消さないでください（Fullはexeの中に入っています。Liteは `<ゲーム名>.exe --licenses` で表示します）。改変版を公式のHtml2Exe by Gogashareと名乗ることだけ避けてください。第三者コンポーネントは
[NOTICE](NOTICE)、ライセンス全文は `THIRD-PARTY-LICENSES.txt`、プライバシーは [PRIVACY.md](PRIVACY.md)
（テレメトリなし）、ソースからのビルドは [BUILDING.md](BUILDING.md)。
