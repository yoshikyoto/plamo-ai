## PLaMo とは

PLaMo（プラモ）は、Preferred Networks が開発する、日本語の理解と生成を重視した大規模言語モデルシリーズです。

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
        ├── configfile/   # ~/.plamo/config.toml の読み書き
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

golangci-lint v2.15.0 を使います。公式リリースから OS と CPU に合うアーカイブを取得し、展開した `golangci-lint` を `PATH` が通っているディレクトリに置きます。 [公式リリース v2.15.0](https://github.com/golangci/golangci-lint/releases/tag/v2.15.0)

`src/` に Go モジュールとソースコードがある状態で、次のコマンドを実行します。

```sh
cd src
golangci-lint run ./...
```

設定ファイルは、Go モジュールの作成前でもリポジトリのルートから検証できます。

```sh
golangci-lint config verify --config src/.golangci.yml
```
