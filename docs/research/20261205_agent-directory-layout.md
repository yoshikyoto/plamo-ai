# Claude Code と Codex のディレクトリ構成

調査日: 2026-12-05

## リポジトリ内の配置先

| 用途 | Claude Code | Codex |
| --- | --- | --- |
| 開発ルール | `CLAUDE.md` | `AGENTS.md` |
| スキル | `.claude/skills/` | `.agents/skills/` |
| プロジェクト設定 | `.claude/settings.json` | `.codex/config.toml` |

Claude Code は固有設定とスキルを `.claude/` に配置する。Codex はスキルと固有設定の配置先を分けている。ディレクトリ全体を共有すると固有設定が混在するため、スキルだけを共有する。

## スキルの共通化

両ツールは Agent Skills 仕様に対応している。共通スキルは `.agents/skills/<skill-name>/SKILL.md` に配置し、`.claude/skills` から相対シンボリックリンクで参照する。共通仕様の範囲で記述し、ツール固有の拡張に依存しないようにする。

```text
.
├── AGENTS.md
├── CLAUDE.md
├── .agents/
│   └── skills/
│       └── prepare-github-project/
│           └── SKILL.md
└── .claude/
    └── skills -> ../.agents/skills
```

```sh
mkdir -p .claude
ln -s ../.agents/skills .claude/skills
```

Git ではリンクをモード `120000` で管理する。Windows などで `core.symlinks=false` の場合は通常ファイルとして展開されるため注意する。

Claude Code の公式資料には個々のスキルディレクトリへのリンクの対応が明記されているが、skills ディレクトリ全体へのリンクについては実機確認が必要。

## 開発ルールの共通化

`AGENTS.md` を正本とし、ルートの `CLAUDE.md` に以下を記載する。

```markdown
@AGENTS.md
```

Claude Code v2.1.277 以降には AGENTS.md の直接読み込みもある。既定では CLAUDE.md がない場合に読み込むため、旧バージョンとの互換性も考慮して明示的なインポートを採用する。

## 確認方法

```sh
git ls-files -s .claude/skills
readlink .claude/skills
test -f .claude/skills/prepare-github-project/SKILL.md
```

Claude Code の新規セッションでスキル一覧と `/context all` を確認する。Codex でもスキル一覧を確認する。

## 参考資料

- [Claude Code: Skills](https://code.claude.com/docs/en/skills)
- [Claude Code: Memory](https://code.claude.com/docs/en/memory)
- [Codex: Skills](https://developers.openai.com/codex/skills)
- [Codex: Config basics](https://developers.openai.com/codex/config-basic)
- [Agent Skills: Specification](https://agentskills.io/specification)
