---
name: prepare-github-project
description: リポジトリ用の GitHub Project を作成するときに使用する。
---


* リポジトリに GitHub Project が紐づいていない場合は Project を作成し、リポジトリに紐づける
  * プロジェクトの指定が特になければリポジトリと同じ名前にする
* Status ビューを Board レイアウトで作成する
  * 「未着手」「実装中」「開発環境リリース済み」「本番環境リリース済み」「完了」のレーンを作成する
  * 各レーンの Description は空にする
* Roadmap ビューを Roadmap ビューで作成する
* リポジトリに以下のラベルを作成する
  * `human-design-review`
  * `human-code-review`
  * `human-review`
* どれか一つラベルが付与されている Issue だけを確認できる Review ビューを TAble レイアウトで作成する
