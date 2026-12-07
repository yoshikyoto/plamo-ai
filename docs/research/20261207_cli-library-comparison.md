# PLaMo CLI の引数解析と対話入力の比較

[Issue #5](https://github.com/yoshikyoto/plamo-ai/issues/5) では、Go 標準の `os.Args` で単発実行と対話モードを分ける。端末上の対話画面には Bubble Tea と Bubbles を採用し、モデル名、スクロールできる会話欄、画面下部の入力欄を表示する。端末画面を使えない場合の行入力は `bufio.Reader` で扱う。

## 候補の比較

GitHub のスター数は 2026 年 12 月 7 日時点。引数解析では位置引数とヘルプ表示、対話入力では入力行の編集、描画、標準入力の扱いを比較した。

| 用途 | 候補 | スター数 | 機能と PLaMo CLI への適合 |
| --- | --- | ---: | --- |
| 引数解析 | Go 標準の `os.Args` と `flag` | — | `os.Args` から引数を受け取り、利用例と入力エラーの文言をアプリ側で定義できる。フラグが必要になれば標準の `flag` で各フラグと説明を登録できる。 [Go の os リファレンス](https://pkg.go.dev/os#hdr-Variables)・[Go の flag リファレンス](https://pkg.go.dev/flag) |
| 引数解析 | Cobra | 44,981 | コマンドごとに位置引数の個数、フラグ、エラー時の使用法を設定できる。複数のサブコマンドと共通フラグを持つ CLI に向く。公式ガイドにはコマンド構成とフラグの例がある。 [Cobra 公式ガイド](https://cobra.dev/docs/how-to-guides/working-with-commands/)・[GitHub](https://github.com/spf13/cobra) |
| 引数解析 | Kong | 3,214 | 構造体のフィールドとタグから、位置引数やフラグの定義とヘルプをまとめて管理できる。引数の型や規則が増える CLI に向く。README に入力規則と自動生成されるヘルプの例がある。 [Kong 公式 README](https://github.com/alecthomas/kong#readme) |
| 対話入力 | Go 標準の `bufio.Reader` | — | 標準入力を改行で区切って読み、応答を端末に順に出力できる。`io.Reader` に端末やテスト用の文字列を渡せる。API リファレンスには EOF 時に読み取り済みの文字列も返すことが明記されている。 [Go の bufio リファレンス](https://pkg.go.dev/bufio#Reader.ReadString) |
| 対話入力 | Liner | 1,101 | 1 行のプロンプトでカーソル移動、入力履歴、タブ補完を扱える。入力方法を拡張しつつ行単位の画面を維持する場合に向く。README に対応キーと履歴・補完の設定例がある。 [Liner 公式 README](https://github.com/peterh/liner#readme) |
| 対話入力 | Bubble Tea | 46,075 | 入力イベントに応じて画面を更新できる。会話欄と入力欄を分けたり、画面内に操作ガイドを配置したりする場合に向く。公式チュートリアルに状態管理と描画の例があり、チャットのサンプルもある。 [Bubble Tea 公式チュートリアル](https://github.com/charmbracelet/bubbletea#tutorial)・[チャットのサンプル](https://github.com/charmbracelet/bubbletea/tree/main/examples/chat) |

## 端末での表示と操作

以下は、各候補を `plamo` に組み込んだ場合の表示案。モデル ID と応答は例示で、ライブラリの動作は上記の公式資料を参照した。

### Go 標準ライブラリによる行単位の対話

モデル名を最初に表示し、プロンプトと応答を端末のスクロール履歴に順に残す。空行は読み飛ばし、チャット API のエラーを表示した後も次の入力を受け付ける。

```text
$ plamo
モデル plamo-example
> JSON とは何ですか？
JSON はデータをテキストで表す形式です。
> /exit
$
```

単発実行では応答本文を標準出力に書く。パイプの後段でそのまま扱える。

```text
$ plamo "JSON とは何ですか？"
JSON はデータをテキストで表す形式です。
```

### Cobra と Kong によるヘルプ表示

Cobra はコマンドごとに使用法やフラグを表示できる。Kong は構造体に定義した位置引数と説明を `Arguments` 欄に表示できる。どちらの候補でも、対話中にどのようなプロンプトを表示するかは入力処理側で決める。 [Cobra 公式ガイド](https://cobra.dev/docs/how-to-guides/working-with-commands/)・[Kong のヘルプ表示例](https://github.com/alecthomas/kong#help)

```text
Cobra
$ plamo --help
Usage:
  plamo [prompt]

Flags:
  -h, --help   使い方を表示

Kong
$ plamo --help
Usage: plamo [<prompt>]

Arguments:
  [<prompt>]   1 回だけ送信するプロンプト

Flags:
  -h, --help   使い方を表示
```

### Liner による入力行の編集

行単位の見た目を保ったまま、直前の入力を ↑ で呼び戻して編集できる。以下は、入力履歴に登録されたプロンプトを呼び戻した場面。タブ補完に `/exit` と `/quit` を出すには、補完候補をアプリ側で設定する。 [Liner のキー操作と補完例](https://github.com/peterh/liner#readme)

```text
モデル plamo-example
> JSON とは何ですか？
JSON はデータをテキストで表す形式です。
> JSON とは何ですか？
```

### Bubble Tea による会話欄と入力欄の描画

会話欄をスクロールしながら、入力欄と操作ガイドを画面内に固定する構成を取れる。アプリ側で会話の表示状態、入力イベント、端末サイズ変更時のレイアウトを扱う。 [Bubble Tea のチャットサンプル](https://github.com/charmbracelet/bubbletea/tree/main/examples/chat)

```text
┌─ PLaMo · plamo-example ────────────────┐
│ You    What is JSON?                   │
│ PLaMo  A text format for data.         │
│                                        │
├────────────────────────────────────────┤
│ >                                      │
└────────────────────────────────────────┘
  Enter 送信   /exit 終了
```

## 行単位の対話に標準ライブラリを使う理由

今回必要な入力は、シェルから受け取る 1 個のプロンプトか、対話モードでの改行ごとの入力。`os.Args` でモードと引数の個数を判定し、`bufio.Reader.ReadString('\n')` で対話の 1 行を読み取れる。改行のない最終行も EOF と一緒に受け取れるため、残った入力を一度処理してから終了する仕様を実装できる。 [Go の os リファレンス](https://pkg.go.dev/os#hdr-Variables)・[Go の bufio リファレンス](https://pkg.go.dev/bufio#Reader.ReadString)

候補の中では、Cobra のコマンド別ヘルプ、Kong の引数定義とヘルプの一体化、Liner の画面構成を保ったまま入力編集を拡張できる点、Bubble Tea の会話欄と入力欄を描き分けられる点が、それぞれ別の要件に適している。

## 入力欄を固定する場合の追加調査

端末内の対話画面を上下に分け、会話をさかのぼっている間も入力欄を最下部に表示する構成を調べた。画面表示用の会話は起動中にメモリに保持し、API にはその回の入力だけをメッセージとして送る。

### 画面ライブラリの比較

| 候補 | GitHub スター数 | 固定入力欄とスクロール | PLaMo CLI 側で扱う処理 |
| --- | ---: | --- | --- |
| **Bubble Tea + Bubbles** | 46,075 / 9,094 | `viewport` と `textinput` を上下に描画する。`viewport` はページ送りとマウスホイールに対応。公式チャット例には入力欄の配置と端末サイズ変更の処理がある。 | ページ送りを会話欄に渡して入力欄のフォーカスを維持する。応答を受け取ったときは、その時点で最下部を見ている場合だけ新着に追従する。API 呼び出しは `tea.Cmd` で行い、結果を画面の更新に渡せる。 [公式チャット例](https://github.com/charmbracelet/bubbletea/blob/main/examples/chat/main.go)・[viewport](https://pkg.go.dev/charm.land/bubbles/v2/viewport)・[tea.Cmd](https://pkg.go.dev/charm.land/bubbletea/v2#Cmd)・[Bubbles](https://github.com/charmbracelet/bubbles) |
| **tview** | 14,169 | `Flex` の下段を固定し、`TextView` を上段、`InputField` を下段に置く。`TextView` にスクロールと折り返しがある。 | アプリの入力処理でページ送りを `TextView` に渡す。API 呼び出しは画面の処理とは別の goroutine で行い、応答を `QueueUpdateDraw` で反映する。 [縦配置とサイズ指定](https://pkg.go.dev/github.com/rivo/tview#Flex.AddItem)・[TextView](https://pkg.go.dev/github.com/rivo/tview#TextView)・[画面更新](https://pkg.go.dev/github.com/rivo/tview#Application.QueueUpdateDraw)・[GitHub](https://github.com/rivo/tview) |
| **Termdash** | 3,049 | `SplitHorizontal` と `SplitFixedFromEnd` で下段の高さを固定できる。`Text` と `TextInput` があり、`Text` にはスクロールキーとマウスの設定がある。 | ダッシュボード用のコンテナに、会話欄・入力欄・キー操作を割り当てる。新着時の表示位置は試作で確認する。 [レイアウト](https://pkg.go.dev/github.com/mum4k/termdash/container#SplitFixedFromEnd)・[Text のスクロール設定](https://pkg.go.dev/github.com/mum4k/termdash/widgets/text#ScrollKeys)・[入力欄の例](https://github.com/mum4k/termdash#the-textinput) |
| **Vaxis** | 118（GitHub ミラー） | `ui.Column` に `CustomScrollView` と `TextField` を配置できる。`FollowOutput` は最下部にいるときだけ新着に追従する。 | 入力欄と会話欄のキー操作を割り当てる。通常の端末スクロール履歴を活かす方式も提供しているため、固定入力欄を持つ全画面表示とは実端末で使い勝手を比較できる。 [画面配置](https://pkg.go.dev/git.sr.ht/~rockorager/vaxis/ui#Column)・[CustomScrollView](https://pkg.go.dev/git.sr.ht/~rockorager/vaxis/ui#CustomScrollView)・[TextField](https://pkg.go.dev/git.sr.ht/~rockorager/vaxis/ui#TextField)・[GitHub ミラー](https://github.com/rockorager/vaxis) |
| **gocui** | 386 | 固定位置の編集用 `View` と会話用の `View` を作れる。`SetOrigin` で会話欄の表示位置を動かせる。 | ウィンドウサイズに合わせた座標、キー割り当て、自動追従、スクロール位置の範囲をアプリ側で制御する。 [View の API](https://pkg.go.dev/github.com/awesome-gocui/gocui#View.SetOrigin)・[GitHub](https://github.com/awesome-gocui/gocui) |
| **tcell** | 5,249 | キー、マウス、リサイズ、文字セルの描画を扱う基盤。全角文字や書記素クラスタの描画にも対応する。 | 入力の編集、フォーカス、固定レイアウト、折り返し、スクロールを組み立てる。tview は tcell の上にこれらの画面部品を提供している。 [tcell 公式 README](https://github.com/gdamore/tcell#readme)・[tview の依存定義](https://github.com/rivo/tview/blob/v0.42.0/go.mod) |

スター数の確認日は 2026 年 12 月 7 日。スター数は普及の目安として掲載した。固定入力欄の API と導入例を選定の判断材料にした。

### 小さな試作で確認したこと

Go 1.27.4 で、Bubbles v2.2.2（Bubble Tea v2.1.1）と tview v0.42.0 をそれぞれ別の一時モジュールで動かした。Bubbles は部品の描画文字列、tview は tcell の仮想画面で確認した。

| 確認項目 | 結果 |
| --- | --- |
| 日本語の下書きを残して会話をページ送りする | 両方とも入力欄のフォーカスを維持したまま、会話欄の表示位置だけが変わった。tview の試作では、入力欄にフォーカスを置いたまま、会話欄のハンドラーにページ送りイベントを直接渡した。 |
| 過去の会話を読んでいる間に応答が追加される | 両方とも読んでいた位置を維持できた。 |
| 画面サイズを変える | 両方とも入力欄が最下部に残った。tview の仮想画面では日本語の先頭文字が端末セル 2 つ分の幅で描画されることも確認した。 |

実端末での日本語 IME の変換確定、マウスホイール、端末のリサイズイベントは未検証。画面を採用する場合は、パイプ入力と EOF を処理する行入力経路、全画面表示中に API のエラー本文を標準エラー出力へ書いた場合の描画も確認する。 [Issue #5](https://github.com/yoshikyoto/plamo-ai/issues/5)

### 固定入力欄を持つ対話画面の選定結果

対話画面には **Bubble Tea + Bubbles** を採用する。会話欄に `viewport`、画面下部の入力欄に `textinput` を使う。会話欄と入力欄を組み立てる公式例があり、キー操作と API 応答を状態更新にまとめられる。チャットの送受信中にも履歴をスクロールする構成に向いている。

**tview** も主要な候補。縦の `Flex` に標準部品を並べるだけで基本の画面を作れるため、固定した入力欄とテキストの会話欄を中心にする場合は特に扱いやすい。新着への追従を部品側に任せたい場合は **Vaxis** の `FollowOutput` が候補になる。
