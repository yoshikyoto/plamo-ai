---
name: go-prepare-lint
description: Go リポジトリの lint を導入・整備するときに使う。golangci-lint などの設定、バージョン管理、ローカル実行手順、CI 連携を対象とする。
---

# 構成を確認する

- このリポジトリでは go を使っていることを確認する
- `go.mod` があるディレクトリと同じディレクトリに `.golangci.yml` を作成する

# .golangci.yml の中身

デフォルトでは以下の中身とする。プロジェクトの事情に応じて追加したり削除したりしても良い。

```yaml
version: "2"

linters:
  default: standard
  settings:
    staticcheck:
      # 既定設定を基準に、いくつかのルールをマイナス（無効化）する
      checks:
        - all
        - -ST1000 # パッケージコメントの欠落や、「Package パッケージ名」で始まらないコメントを指摘する。
        - -ST1005 # エラー文の先頭の不要な大文字や、末尾の句読点・改行を指摘する。
        - -ST1020 # 公開関数のドキュメントコメントが関数名で始まらない場合に指摘する。
        - -ST1021 # 公開型のドキュメントコメントが型名で始まらない場合に指摘する。
        - -ST1022 # 公開変数・定数のドキュメントコメントが宣言名で始まらない場合に指摘する。
```

# pre-commit を設定する

- Git の `pre-commit` フックで、現在の作業ツリーの `go.mod` があるディレクトリに移動し、`golangci-lint run ./...` を直接実行する。lint が失敗したらフックも非ゼロで終了し、コミットを止める。フックを有効にする手順は README に記載する。
- `pre-commit` フレームワークと併用する場合は、作業ツリーの lint をフレームワークの呼び出し前に実行する。フレームワークはフックの実行中に未ステージの変更を一時退避する。 [pre-commit の動作](https://pre-commit.com/#pre-commit)
- lint が失敗するコードをステージし、修正を未ステージのままフックが通ることを確認する。CI が設定されていれば、PR の lint でコミットされたコードを検証する。

# GitHub Actions を設定する

- 既存の GitHub Actions のワークフローに合わせて lint ジョブを追加し、`pull_request` で実行する。
- 既存の指定がなければ、`actions/setup-go` の `go-version-file` に対象の `go.mod` を指定する。`golangci/golangci-lint-action` の `working-directory` にモジュールのディレクトリを指定し、ローカルと同じバージョンの golangci-lint と同じ設定で検証する。 [setup-go](https://github.com/actions/setup-go)・[golangci-lint-action](https://github.com/golangci/golangci-lint-action)
- マージ前に lint を必須にする場合は、対象ブランチのルールセットまたはブランチ保護に lint ジョブを登録する。必須チェックが保留のままにならないよう、対象の PR でワークフローが実行されることを確認する。 [GitHub Actions の実行条件](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/trigger-a-workflow)
