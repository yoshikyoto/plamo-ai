# plamo-ai の Go ディレクトリ構成

`plamo-ai` は、PLaMo API を使う対話型 CLI です。起動コマンドは `plamo` とし、Go のソースコードと `go.mod` を `src/` 以下に置きます。`src/` が Go モジュールのルートです。 [README](../../README.md)・[PLaMo API 利用ガイド](../plamo-api.md)

## 参考記事から取り入れること

- **Go 公式ガイド**では、CLI の補助パッケージを `internal/` に置き、外部からのインポートを制限する構成を紹介しています。`cmd/` は実行コマンドをまとめる慣例です。このプロジェクトでは `src/cmd/plamo/` とし、ディレクトリ名をインストール後のコマンド名に揃えます。 [Organizing a Go module](https://go.dev/doc/modules/layout)
- **OpenAI のハーネスエンジニアリング記事**では、業務ドメインごとにレイヤーを設けています。図を利用側から読むと、主な依存関係は `UI → Runtime → Service → Repo → Config → Types` です。認証や外部サービス連携などは `Providers` を介して扱い、許可した依存関係をリンターと構造テストで検証します。このプロジェクトでは、コードの配置と依存ルールを `README.md` にまとめ、`AGENTS.md` から参照できるようにします。 [ハーネスエンジニアリング](https://openai.com/index/harness-engineering/#enforcing-architecture-and-taste)

## ディレクトリ構成

対話機能を `chat` ドメインにまとめ、端末 UI を `cli`、対話中の状態管理を `session`、会話の操作を `service` が担います。記事の `UI`、`Runtime`、`Service` に対応する構成です。

```text
plamo-ai/
├── AGENTS.md
├── README.md
├── docs/
│   └── research/
└── src/
    ├── go.mod
    ├── go.sum
    ├── cmd/
    │   └── plamo/
    │       └── main.go
    └── internal/
        ├── cli/
        └── chat/
            ├── session/
            ├── service/
            ├── configfile/
            └── plamoapi/
```

`go.sum` は、依存モジュールのチェックサムが記録される際に `src/` 直下に生成されます。テストの `*_test.go` は対象パッケージと同じディレクトリに置きます。

| パス | 役割 |
| --- | --- |
| `src/cmd/plamo/` | 設定ファイル、API クライアント、会話サービス、セッションを組み立てて CLI を起動する |
| `src/internal/cli/` | 端末入出力、対話ループ、`/model` の選択画面、`/exit` と `/quit` を扱う |
| `src/internal/chat/session/` | 起動時にモデル一覧を取得し、選択中のモデルなど対話中の状態を管理する |
| `src/internal/chat/service/` | モデル一覧の取得、モデル選択の保存、メッセージ送信を提供する |
| `src/internal/chat/configfile/` | `~/.plamo/config.toml` に選択中のモデル ID を読み書きする |
| `src/internal/chat/plamoapi/` | Models API と Chat Completions API の HTTP 通信を担当する |

## パッケージ間の依存関係

矢印は、インポートする側からインポートされる側への向きです。

```text
cli        → chat/session
session    → chat/service
plamoapi   → chat/service
cmd/plamo  → cli, chat/session, chat/service, chat/configfile, chat/plamoapi
```

API 呼び出しやモデル選択の保存に必要なインターフェースと、モデルやメッセージの型は `service` に定義します。`plamoapi` はその型を使って API の応答を変換します。`configfile` はモデル ID を文字列で扱うインターフェースを満たし、モジュール内の他パッケージへの依存を持たずに実装できます。`main.go` が両方の実装を `service` に渡します。

`/model` では、`cli` が選択画面を表示し、選ばれたモデルを `session` に渡します。`session` は `service` に保存を依頼し、保存に成功したら選択中のモデルを切り替えます。モデルを切り替える処理は、端末や実際の API に接続せずにテストできます。

Go は `src/internal/` 配下のパッケージをインポートできる範囲を `src/` 以下に制限します。上記の依存ルールを CI で検証する場合は、`go list` で各パッケージの直接インポートを取得し、許可した組み合わせと照合します。 [Go 公式の `internal` の説明](https://go.dev/doc/modules/layout#package-or-command-with-supporting-packages)

## 実装後の起動と検証

ローカル開発と CI は `src/` を作業ディレクトリにします。

```sh
cd src
go run ./cmd/plamo
go test ./...
go install ./cmd/plamo
```
