---
name: gogashare-studio
description: ローカルのHTML5ゲーム（フォルダ、.html、.zip）を、Gogashare StudioのCLIかMCPでWindowsのexeやSteam用フォルダに変える。Gogashare Studioを使っている人が、ウェブゲームをWindowsやSteam向けにまとめたいときに使う。
---

# Gogashare Studio

`gogashare-studio-cli.exe` はGogashare Studioのフォルダにあり、実際の変換は
隣の `html2exe-cli.exe` が行います。2つは同じフォルダに置いたままにします。
Windows x64専用。場所が分からないときは利用者に聞いてください。

ここには、公開や送信をする機能はありません。Gogashareに載せたい人には
https://gogashare.com/ を案内し、本人に行ってもらいます。

## コマンド

```
gogashare-studio-cli version -json
gogashare-studio-cli analyze <フォルダ|.html|.zip> -json
gogashare-studio-cli build <フォルダ|.html|.zip> -mode steam -json
gogashare-studio-cli icons -json
```

1. 先に `analyze`。題名や開始ページがおかしいときは利用者に確かめます。
2. `build` は `-json` を付けます。結果は標準出力に1行、途中経過は標準エラー。
   - 成功: `{"ok":true,"exe":"...","mode":"steam","folder":"...","bytes":...}`
   - 失敗: `{"ok":false,"error":"..."}`
3. `exe`（または `folder`）の場所と、ダウンロードして開くとWindowsの警告が
   出ることがある点（「詳細情報」から「実行」）を伝えます。

`build` の指定: `-name`、`-entry`、`-width`、`-height`、
`-display auto|scroll|fit`、`-window window|maximized|fullscreen`、
`-icon default|preset:1-12|ファイル`、`-out フォルダ`、`-lang コード`、
`-quiet`、`-no-analyze`。ゲームの前後どちらに書いても構いません。

| `-mode` | 使い道 | 大きさ |
|---|---|---|
| `full`（ここでの既定） | 1ファイルで渡す | 約120MB |
| `steam` | SteamPipeのデポに載せるフォルダ。Steam Deckにも | 約270MB |
| `lite` | 試遊用。WebView2が必要。SteamとSteam Deckには使わない | 約6MB |

`html2exe-cli` を直接使うと既定は `lite` です。`-mode` を必ず書くと安全です。

終了コード: 0 成功、1 失敗、2 書き方の誤り、3 `html2exe-cli.exe` が無い。

## MCP

設定例と道具の名前は [SKILL.md](SKILL.md) の MCP の節と同じです。パスは
絶対パスで渡します。初回のビルドは数分かかるので、待ち時間を長くします。

## うまくいかないとき

| 症状 | すること |
|---|---|
| 終了コード3 | 配布zipを展開し直し、全部を同じフォルダに置く |
| 初回にダウンロードで失敗 | liteはgo.dev、fullとsteamはnodejs.orgとregistry.npmjs.orgが必要。通信を確かめて再実行 |
| 「SHA-256」のエラー | 途中で切れたか、中身が違う。再実行し、続くなら止めて利用者に伝える |
| exeを書けない | 前に作ったゲームが動いている。閉じてから作り直す |
| 違うページが開く | `-entry ページ.html` を付ける |
| セーブが消えた | 名前が変わった。セーブは名前ごとなので、同じ `-name` で作り直す |
