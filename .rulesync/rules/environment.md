---
root: false
targets:
  - "*"
globs:
  - "cmd/**/*"
  - "lib/misskey/**/*"
  - "lib/mixi2/**/*"
  - ".env.example"
  - "*docker-compose.yml"
description: 環境変数と必要なAPI権限
---

# 環境設定

主要な環境変数（`.env`で定義）。

- `MISSKEY_API_TOKEN`, `MISSKEY_DOMAIN`: Misskeyボット統合
- `MIXI2_STREAM_ADDRESS`: mixi2 Developer Platformで確認したStreamサーバーアドレス
- `MIXI2_API_ADDRESS`: mixi2 Developer Platformで確認したmixi2 gRPC APIサーバーアドレス
- `MIXI2_CLIENT_ID`: mixi2 Developer Platformで発行したOAuth2クライアントID
- `MIXI2_CLIENT_SECRET`: mixi2 Developer Platformで発行したOAuth2クライアントシークレット
- `MIXI2_TOKEN_URL`: mixi2 Developer Platformで確認したトークンエンドポイントURL
- `YAHOO_API_TOKEN`: ジオコーディング用Yahoo Maps API

**必要なMisskey API権限**：

- アカウント情報へのアクセス
- ノートの作成・削除
- ドライブファイル操作
- リアクション管理
