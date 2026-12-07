## PLaMo とは

PLaMo（プラモ）は、Preferred Networks が開発する、日本語の理解と生成を重視した大規模言語モデルシリーズです。

## 使い方

`src/` で `go install ./cmd/plamo` を実行すると、`plamo` コマンドをインストールできます。

PLaMo API コンソールで発行したキーを環境変数 `PLAMO_API_KEY` に設定します。環境変数が空の場合は `~/.plamo/api_key.txt` から読み込むため、ファイルにはキーを 1 行で保存してください。`~/.plamo` の権限は `0700`、`api_key.txt` の権限は `0600` に設定します。

プロンプトを引数に渡すと、設定ファイル（`~/.plamo/config.toml`）に保存されたモデル、未設定または存在しない場合は作成時刻が最新のモデルに 1 回送信します。生成が完了すると応答テキストを標準出力に表示して終了します。

```sh
plamo "JSON とはなんですか"
```

単発実行では、プロンプトの前に `--model`（または `-m`）を指定して使用するモデルを 1 回だけ上書きできます。指定したモデルは `~/.plamo/config.toml` に保存されません。指定したモデルが利用可能な一覧に存在しない場合は、標準エラー出力にエラーを表示して終了コード `1` で終了します。

```sh
plamo --model plamo-2.1-prime "JSON とはなんですか"
plamo -m plamo-2.1-prime "JSON とはなんですか"
```

複数の引数や空のプロンプト、不正なオプション（プロンプトなしの `--model` 指定、値なしの `--model`、未知のフラグなど）を渡すと、標準エラー出力に入力エラーを表示して終了コード `2` で終了します。チャット API がエラー本文を返すと、その本文を標準エラー出力に表示して終了コード `1` で終了します。

引数なしで `plamo` を起動すると、対話モードが始まり、初期選択したモデルの ID が表示されます。

```sh
plamo
```

端末では画面下部の入力欄で `Ctrl+J` を押すと改行できます。対応端末では `Shift+Enter` でも改行できます。複数行のテキストを貼り付けて編集し、`Enter` で下書き全体を送信します。

`Page Up`・`Page Down` または対応端末のマウスホイールで会話欄をスクロールできます。`/model` を入力するとモデル選択画面が開き、`↑`・`↓` または `j`・`k` で移動して `Enter` でモデルを切り替え、`Esc` でキャンセルできます。選択したモデルは `~/.plamo/config.toml`（権限 `0600`）に保存され、次回の起動時に優先して使われます。対話は `/exit` または `/quit` で終了します。

標準入力または標準出力をパイプなどに接続した場合は、1 行ずつプロンプトを処理して、応答を標準出力に表示します。空行は読み飛ばし、入力が尽きると終了します。`/model` は端末の対話画面専用のため、パイプ接続時は標準エラー出力にエラーを表示して続行します。

モデル一覧が空か、全モデルの作成時刻が欠けていると、標準エラー出力に原因を表示して終了コード `1` で終了します。Deep Research は [Issue #7](https://github.com/yoshikyoto/plamo-ai/issues/7) で扱います。

## ディレクトリ

* `docs/` ドキュメント
  * [PLaMo の概要と API 利用ガイド](docs/plamo-api.md)
  * `research/` 調査結果のドキュメント
    * [Go ディレクトリ構成の調査](docs/research/20261213_go-directory-layout.md)
* `src/` Go モジュールとソースコード
* `AGENTS.md` このプロジェクトに関係ない共通の AI 向けルールを書く
* `README.md` このプロジェクトの説明やこのプロジェクト特有のルールを書く

### Go のディレクトリ構成

`src/` を Go モジュールのルートとし、`go.mod` と `go.sum` を直下に置きます。テストの `*_test.go` は対象パッケージと同じディレクトリに置き、ローカル開発と CI では `src/` を作業ディレクトリとして `go test ./...` を実行します。

```text
src/
├── go.mod
├── go.sum
├── cmd/
│   └── plamo/
│       └── main.go       # 依存関係を組み立てて plamo を起動
└── internal/
    ├── cli/              # 端末入出力、スラッシュコマンド、モデル選択画面
    └── chat/
        ├── session/      # 選択中のモデルなど、対話中の状態を管理
        ├── service/      # モデル一覧の取得、モデル選択の保存、メッセージ送信
        ├── configfile/   # API キーや選択モデルなどの設定ファイルの読み書き
        └── plamoapi/     # PLaMo API との HTTP 通信
```

### パッケージ間の依存ルール

モジュール内の直接インポートは、次の組み合わせに限ります。

| インポートするパッケージ | インポートできるパッケージ |
| --- | --- |
| `cmd/plamo` | `internal/cli`、`internal/chat/` 配下の4パッケージ |
| `internal/cli` | `internal/chat/session` |
| `internal/chat/session` | `internal/chat/service` |
| `internal/chat/plamoapi` | `internal/chat/service` |

`service` が API 呼び出しとモデル選択の保存に必要なインターフェースを定義し、`main.go` が `plamoapi` と `configfile` の実装を渡します。`plamoapi` は API の応答を `service` が定義する型に変換します。

### Go の静的解析

golangci-lint のバージョンは `.tool-versions` で管理します。リポジトリのルートで mise を使ってインストールします。

```sh
mise install golangci-lint
```

Homebrew 版の mise で Sigstore の TUF リポジトリに接続できない場合は、TLS 1.3 に対応した mise v2026.12.2 以降に更新します。 [mise v2026.12.2 のリリースノート](https://github.com/jdx/mise/releases/tag/v2026.12.2)

静的解析は `src/` で実行します。

```sh
cd src
mise exec -- golangci-lint run ./...
```

設定ファイルはリポジトリのルートから検証できます。

```sh
mise exec -- golangci-lint config verify --config src/.golangci.yml
```

#### コミット時の静的解析

`mise install golangci-lint` を実行すると、そのクローンで pre-commit フックが自動で有効になります。`core.hooksPath` や実行可能な Git フックをすでに設定している場合は、既存のフックが優先されます。

フックは `src/` の作業ツリーを解析します。未ステージの変更も解析対象になり、指摘があるとコミットは中断されます。

`main` 向けのプルリクエストと `main` への push では、GitHub Actions がチェックアウトしたコードを同じ golangci-lint のバージョンと設定で解析します。

## プルリクエスト

コンソールでの見た目が変化する場合やインタフェースが変わる場合は、どのような入力がされると、どのようなインタフェースで結果が表示されるのかを PR の説明に記載する
