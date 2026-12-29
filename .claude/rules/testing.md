---
paths:
  - '**/*.go'
---
# 開発プロセス（t-wada式TDD推奨）

このプロジェクトでは、和田卓人氏（t-wada）が推奨するテスト駆動開発（TDD）の実践に従います。

## テストでのモック使用原則

外部のAPIなどに依存する機能のテストでは、実際にアクセスせず、モックを注入する。
HTTPは`httpclient.NewMockHTTPClient`を使う。実装例は`lib/amesh/amesh_test.go`を参照。
