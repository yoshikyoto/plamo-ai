# モデル一覧 API と初期モデル選択の調査

## モデル一覧 API のレスポンス

`GET https://api.platform.preferredai.jp/v1/models` は利用可能なモデルの一覧を返す。API キーを Bearer トークンとして指定する。

```sh
curl --silent --show-error --fail-with-body \
  -H "Authorization: Bearer ${PLAMO_API_KEY}" \
  -H 'Accept: application/json' \
  https://api.platform.preferredai.jp/v1/models
```

### レスポンス例

以下は公式リファレンスの掲載例であり、2026年12月5日時点の実 API の取得結果ではない。現在利用できるモデルの全件を示すものでもない。

```json
{
  "data": [
    {
      "id": "plamo-3.0-prime",
      "created": 1732978800,
      "object": "model",
      "owned_by": "system"
    }
  ],
  "object": "list"
}
```

### フィールド

| フィールド | 型 | 意味 |
| --- | --- | --- |
| `object` | string | 一覧を表す `list` |
| `data` | array | モデル情報の配列 |
| `data[].id` | string | モデル識別子。Chat Completions API の `model` に指定する |
| `data[].created` | integer | モデルの作成時刻 |
| `data[].object` | string | モデルを表す `model` |
| `data[].owned_by` | string | 所有者。公式仕様では現在 `system` |

個別モデルを取得する `GET /v1/models/{model}` も同じ ModelObject を返す仕様であり、追加の能力情報が返るとは記載されていない。

出典: [PLaMo API リファレンス](https://docs.plamo.preferredai.jp/ja/api) の Models API、Index Models、Get Model、ModelObject（2026年12月5日確認）。取得できた公式ページのサンプルは旧モデルを使用しているため、現行モデル一覧の根拠にはしない。

## 初期モデル選択に利用できる情報

| 判断材料 | 利用可否・注意点 |
| --- | --- |
| モデル ID | 既知の汎用モデルの識別、優先順位の適用が可能 |
| 作成時刻 | 比較は可能だが、最新の作成時刻が最新の推奨汎用モデルを意味する保証はない |
| 配列の順序 | 推奨順や新しい順であるとの保証は確認できない |
| object / owned_by | 現行仕様では固定値のため、モデル間の優先順位には使えない |
| 用途・対応 API・料金・推奨フラグ | 公開されている ModelObject に専用フィールドがない |

したがって、一覧の先頭や作成時刻だけで汎用チャットに適したモデルを選べるとは限らない。モデル ID と別途定義した選択ポリシーを組み合わせる必要がある。

## 既存実装との関係

[#1](https://github.com/yoshikyoto/plamo-ai/issues/1) の [PR #3](https://github.com/yoshikyoto/plamo-ai/pull/3) では、`data[].id` のみを読み取り、`service.Model` に ID を保持する。API の配列順のまま CLI に表示する実装である。テストでは `plamo-3.1-prime` と `plamo-3.0-fin-beta` が使われているが、これはモックであり実 API の一覧ではない。

ID に基づく選択であれば現在の型で足りる。作成時刻を基準に採用する場合は型とデコード処理の拡張が必要になる。

## 初期選択の候補（未確定）

| 方法 | 利点 | 課題 |
| --- | --- | --- |
| 既知の汎用モデル ID を優先 | 挙動が明確でテストしやすい | 新モデルへの対応にはポリシー更新が必要 |
| ID の命名規則から汎用モデルを判別し、バージョン順に選ぶ | 将来のモデルに追従しやすい | 命名規則の保証がなく、beta や未知の派生モデルへの対処が必要 |
| 作成時刻が最新のモデルを選ぶ | 比較が容易 | 特化モデルや試験版を選ぶ可能性がある |
| 一覧の先頭を選ぶ | 実装が単純 | 順序や用途の保証がない |

現段階の候補は、リポジトリの [API 利用ガイド](../plamo-api.md) に記載された `plamo-3.1-prime` を、一覧に存在する場合に優先する方法。存在しない場合のフォールバックは未決定とする。モデル一覧が空の場合や未知のモデルしか存在しない場合に、誤ったモデルを黙って選択しない方針も検討する。

## 今後の確認事項

* 有効な API キーで一覧を取得し、実際のモデル ID、created の値、並び順、追加フィールドの有無を確認する。
* プランやテナントによって一覧が変わるかを確認する。
* 初期選択対象となる汎用モデル、beta の扱い、優先モデルが存在しない場合の挙動を決定する。

関連 Issue: [#5 CLI 起動時のモデル初期選択とチャットの送受信](https://github.com/yoshikyoto/plamo-ai/issues/5)。今回の調査では認証済み実 API の呼び出しは行っていない。
