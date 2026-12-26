# hato-bot-go

[鳩bot](https://github.com/dev-hato/hato-bot)の`amesh`コマンドをGoで実装しています。
地名や緯度・経度を指定すると、OpenStreetMapの地図に気象庁の雨雲と落雷の情報を重ねたPNG画像を生成します。
CLIで保存するか、Misskeyやmixi2のボットから投稿できます。

## CLIで画像を作る

[go.mod](go.mod)に対応するGoと、[Yahoo!デベロッパーネットワーク](https://developer.yahoo.co.jp/)のClient IDが必要です。
地名の検索に使うClient IDを環境変数`YAHOO_API_TOKEN`に設定してください。
座標を直接指定する場合も、起動時にこの値を確認します。

```sh
go run ./cmd/cli amesh 東京
go run ./cmd/cli amesh "35.6762 139.6503"
```

**緯度と経度の間は空白です。** CLIは場所を1つの引数として読むため、座標や空白を含む地名は引用符で囲みます。
カンマ区切りは地名として検索されます。
画像は作業ディレクトリに`amesh_<場所>_<UNIX時刻>.png`として保存します。

## ボットとして使う

ボットにメンションを付けて送信します。CLIと違い、ボットでは場所を省略すると東京を指定した扱いになります。

```text
@bot amesh
@bot amesh 大阪
@bot amesh 35.6762 139.6503
```

### 接続先を設定する

[.env.example](.env.example)を参考に、`YAHOO_API_TOKEN`と利用するサービスの環境変数を設定します。
Goから直接起動する場合はシェルの環境変数として渡します。`.env`を読み込むのはDocker Composeです。

- **Misskey** は`MISSKEY_DOMAIN`にホスト名を、`MISSKEY_API_TOKEN`にアクセストークンを設定します。
  インスタンスの「設定」から「API」を開き、アカウント情報の参照、ノートの作成・削除、ドライブ操作、リアクション操作の権限を付けて発行します。
- **mixi2** は[mixi2 Developer Platform](https://developer.mixi.social/)で利用申請し、[アプリケーション](https://developer.mixi.social/applications)を作成します。
  OAuth2の認証情報を`MIXI2_CLIENT_ID`と`MIXI2_CLIENT_SECRET`、トークン取得先を`MIXI2_TOKEN_URL`に設定します。
  gRPCの接続先は`MIXI2_API_ADDRESS`と`MIXI2_STREAM_ADDRESS`に分かれています。

### 起動する

リポジトリのルートから、使用するサービスに対応したコマンドを1つ実行します。

| 接続先  | 直接起動                   | 実行ファイルの作成                                      |
| ------- | -------------------------- | ------------------------------------------------------- |
| CLI     | 上の実行例を参照           | `go build -o hato-bot-go ./cmd/cli`                     |
| Misskey | `go run ./cmd/misskey_bot` | `go build -o hato-bot-go-misskey-bot ./cmd/misskey_bot` |
| mixi2   | `go run ./cmd/mixi2_bot`   | `go build -o hato-bot-go-mixi2-bot ./cmd/mixi2_bot`     |

### Docker Composeで起動する

初回は`cp .env.example .env`で設定ファイルを作成し、接続先と認証情報を記入します。
次の例はMisskey用です。mixi2の場合は`misskey.docker-compose.yml`を`mixi2.docker-compose.yml`に置き換えます。

```sh
export TAG_NAME=local
docker compose -f docker-compose.yml -f misskey.docker-compose.yml up --build -d --wait
```

自動リロードを使う場合は、代わりに次を実行します。
開発用のAirは既定でMisskeyを起動します。
mixi2で開発する場合は[.air.toml](.air.toml)の`[build]`で、有効な`cmd`を`cmd/mixi2_bot/main.go`の行に切り替えます。

```sh
TAG_NAME=local docker compose -f docker-compose.yml -f dev.docker-compose.yml up --build
```

## 期待した応答がないとき

- **ボットが反応しない** — 接続ログを確認します。MisskeyはWebSocket、mixi2はgRPCでメンションを受信します。
  両ボットの`/status`はポート8080でプロセスの応答を確認できますが、外部サービスへの接続状態までは確認しません。
  Composeの既定設定ではホストにポートを公開しません。
- **地名を検索できない** — 座標で試し、地図を生成できたらYahoo!のClient IDとAPIの利用制限を確認します。
- **地図の一部が空白になる** — タイルや落雷データを取得できなくても画像を返す場合があります。ログで取得エラーを確認してください。
- **Misskeyに画像を投稿できない** — トークンのドライブ操作権限とインスタンスのファイルサイズ制限を確認します。

## 開発と検証

```sh
go mod download
go test ./...
uv tool run pre-commit install
```

コミット時はGitleaksで認証情報の混入を検査します。
文書の検査は[package.json](package.json)の`engines`に合うNode.jsとnpmで`npm ci`、`npm run lint:text`の順に実行します。
`npm run lint`にはDockerを使うシークレット検査も含まれます。

- [画像生成](lib/amesh/amesh.go)ではWebメルカトル図法で座標をピクセルに変換します。
  極に近づくと距離円の描画負荷が高くなるため、投影範囲外の緯度は拒否します。
  地図と雨雲のタイルを順番に重ね、10 km刻みで50 kmまでの距離円と、水色の落雷マーカーを描きます。
  距離円は地球の曲率を考慮した点を線分で結んで近似します。
- ボットのコマンド解析は`ParseAmeshCommand`を共有しています。
  受信後の処理は[Misskey](cmd/misskey_bot/main.go)と[mixi2](lib/mixi2/handler.go)、CLIの引数処理は[別の入口](cmd/cli/main.go)で確認します。
- SDK更新時は[CIの整形手順](scripts/pr_format/pr_format/format.sh)に合わせ、`mockgen`を用意して`go generate ./...`でモックを更新してから`go fix ./...`を実行します。古いモックが残ると型チェックに失敗します。

[MITライセンス](LICENSE)
