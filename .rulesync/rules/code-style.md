---
root: false
targets:
  - "*"
globs:
  - "cmd/**/*"
  - "lib/**/*"
  - "scripts/**/*"
description: コードを書く際の規約
---

# コーディング規約

## コメント記述

- **ソースコード内のコメントは日本語で記述すること**
- 関数の説明、変数の説明、処理の説明はすべて日本語を使用
- 英語のコメントは避け、日本語で分かりやすく記述する
- パッケージレベルのドキュメントコメントも日本語で記述

### コメント記述の例

```go
// CreateAmeshImage 気象レーダー画像を作成する
func CreateAmeshImage(lat, lng float64, zoom, aroundTiles int) (*image.RGBA, error) {
    // 最新のタイムスタンプを取得
    timestamps, err := getLatestTimestamps()
    if err != nil {
        return nil, errors.Wrap(err, "Failed to getLatestTimestamps")
    }
    // ...
}
```

## 関数設計の原則

- **context.Context型の引数を除いたメソッドの引数が3つ以上ある場合はそれらを構造体としてまとめる**
  - 引数の数を減らし、可読性を向上させる
  - 引数の順序に依存しないよう設計する
  - 構造体のフィールドには適切な日本語コメントを付ける

- **errorを除いたメソッドの返り値が2つ以上ある場合はそれらを構造体としてまとめる**
  - 返り値の意味を明確にする
  - 将来の拡張に対して柔軟性を保つ
  - 構造体のフィールドには適切な日本語コメントを付ける

### 関数設計の原則の例

```go
// DrawCircleRequest 円の描画リクエスト構造体
type DrawCircleRequest struct {
    Img      *image.RGBA // 描画対象の画像
    CenterX  int         // 中心のX座標
    CenterY  int         // 中心のY座標
    Radius   int         // 半径
    Color    color.RGBA  // 描画色
}

// DrawCircle 円を描画する
func DrawCircle(ctx context.Context, req *DrawCircleRequest) error {
    // 実装...
}
```
