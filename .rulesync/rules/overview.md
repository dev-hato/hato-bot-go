---
root: true
targets:
  - "*"
globs:
  - "**/*"
description: 本リポジトリで作業する際のAIエージェント向けのガイド
---

# 本リポジトリで作業する際のガイド

このファイルは、AIエージェントがこのリポジトリでコードを扱う際のガイダンスを提供します。

`CLAUDE.md`、`AGENTS.md`、`.claude/rules/`はrulesyncで生成しています。
`.github/`の`copilot-instructions.md`と`instructions/`も同様です。
`.claude/skills/`、`.agents/skills/`、`.github/skills/`配下のスキルも同様です。
直接編集せず、`.rulesync/rules/`や`.rulesync/skills/`を編集してから`npx --no-install rulesync generate`を実行してください。

## 開発コマンド

セットアップ手順とボットの起動方法（Docker Compose・開発モードの切り替えを含む）は`run-locally`スキルを参照。

## 脆弱性の報告

- レビューで脆弱性を見つけた場合は、公開のIssueやPRに詳細を書かず、まず報告する。
