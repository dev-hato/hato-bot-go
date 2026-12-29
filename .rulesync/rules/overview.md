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

## 概要

これは「hato-bot」の気象レーダー機能のGo実装で、気象庁のデータを使用して気象レーダー画像を生成するameshコマンドを提供します。スタンドアロンプログラムとして実行するか、WebSocketストリーミング接続を使用したMisskeyボット、またはgRPCストリーミング接続を使用したmixi2ボットとして動作させることができます。

**注意**: これは元のPython版hato-botの一部をGoに移植したもので、気象レーダー画像生成とMisskey/mixi2統合に焦点を当てています。

## 開発コマンド

セットアップ手順とボットの起動方法（Docker Compose・開発モードの切り替えを含む）は`run-locally`スキルを参照。

### テストとリンティング

```bash
# 包括的なリンティング実行
npm run lint

# Goコードのフォーマット
go mod tidy
gci write -s default -s standard -s "prefix($(go list -m))" .
```

## 脆弱性の報告

- レビューで脆弱性を見つけた場合は、公開のIssueやPRに詳細を書かず、まず報告する。
