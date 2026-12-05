# PLaMo の概要と API 利用ガイド

PLaMo（プラモ）は、Preferred Networks（PFN）が事前学習から開発する国産の大規模言語モデル（LLM）シリーズです。日本語の理解・文章生成を重視しており、日本語の文書の要約、質問応答、文章の下書きなどに使えます。汎用モデルの **PLaMo 3.1 Prime は API の Free プランで利用できます**。 [PFN の事業紹介](https://www.preferred.jp/ja/business/genai) · [PLaMo 3.1 Prime の公式発表](https://www.preferred.jp/ja/news/pr20261027)

## 主なモデル

| モデル | 主な用途と利用方法 |
| --- | --- |
| PLaMo 3.1 Prime | 要約や質問応答などに使える汎用モデル。PLaMo Chat と PLaMo API で提供され、Web 検索と Deep Research にも対応。 [公式発表](https://www.preferred.jp/ja/news/pr20261027) |
| PLaMo 3 Translate | PLaMo 翻訳に使われる翻訳専用モデル。モデルの重みが公開されており、ライセンス条件に沿って手元の端末や社内サーバーで動かせます。 [PLaMo 翻訳](https://translate.preferredai.jp/translate/) · [モデル公開のお知らせ](https://www.preferred.jp/ja/news/pr20261105) |
| PLaMo 3.0 Fin | 日本の金融知識に特化した小規模モデル。モデルの重みが公開されており、Chat と API では β 版を利用できます。 [公式発表](https://www.preferred.jp/ja/news/pr20261109) |

## API の無料枠と料金

2026年12月2日時点で、PLaMo 3.1 Prime の Free プランは **1分あたり20リクエスト**まで無料です。上限は、同じテナント内の PLaMo Chat と PLaMo API の利用を合算して適用されます。2027年2月1日からは、プランに応じて24時間あたりのリクエスト数やトークン数などの上限も追加される予定です。 [公式の利用上限](https://docs.plamo.preferredai.jp/ja/limit)

Standard プランで PLaMo 3.1 Prime を利用する場合、テキスト生成は100万トークンあたり入力60円、出力250円です。 [公式発表の料金案内](https://www.preferred.jp/ja/news/pr20261027)

Free プランでは、PFN が入力と出力を保存し、学習に利用します。個人情報は入力できません。 [データの取り扱い](https://docs.plamo.preferredai.jp/ja/pricing#freeプラン)

## API を試す

1. アカウントを作成し、API コンソールのプロフィール画面で API キーを発行します。 [API 利用ガイド](https://docs.plamo.preferredai.jp/ja/getting-started) · [API コンソール](https://console.platform.preferredai.jp/profile)
2. 発行したキーを環境変数 `PLAMO_API_KEY` に設定して、次のコマンドを実行します。API は OpenAI 互換の Chat Completions 形式で、OpenAI の Python SDK からも呼び出せます。 [Completion API リファレンス](https://docs.plamo.preferredai.jp/ja/api)

```bash
curl --silent --show-error --fail-with-body \
  https://api.platform.preferredai.jp/v1/chat/completions \
  -H "Authorization: Bearer ${PLAMO_API_KEY}" \
  -H 'Content-Type: application/json' \
  --data-binary @- <<'JSON'
{
  "model": "plamo-3.1-prime",
  "messages": [
    {"role": "user", "content": "PLaMo の特徴を日本語で一文にまとめてください。"}
  ]
}
JSON
```
