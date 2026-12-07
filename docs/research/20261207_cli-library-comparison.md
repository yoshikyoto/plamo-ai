# PLaMo CLI の引数解析と対話入力の比較

[Issue #5](https://github.com/yoshikyoto/plamo-ai/issues/5) の単発実行と対話モードには、Go 標準の `os.Args` と `bufio.Reader` を使う。起動時は引数の個数でモードを判定し、対話モードだけが標準入力を読む。対話モードでは初期選択したモデル名を表示してから入力を待ち、`/exit` と `/quit` で終了する。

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

## 選定結果

今回必要な入力は、シェルから受け取る 1 個のプロンプトか、対話モードでの改行ごとの入力。`os.Args` でモードと引数の個数を判定し、`bufio.Reader.ReadString('\n')` で対話の 1 行を読み取れる。改行のない最終行も EOF と一緒に受け取れるため、残った入力を一度処理してから終了する仕様を実装できる。 [Go の os リファレンス](https://pkg.go.dev/os#hdr-Variables)・[Go の bufio リファレンス](https://pkg.go.dev/bufio#Reader.ReadString)

候補の中では、Cobra のコマンド別ヘルプ、Kong の引数定義とヘルプの一体化、Liner の画面構成を保ったまま入力編集を拡張できる点、Bubble Tea の会話欄と入力欄を描き分けられる点が、それぞれ別の要件に適している。
