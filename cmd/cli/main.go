package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/cockroachdb/errors"

	"hato-bot-go/lib/amesh"
)

// 場所は引数を1つだけ読むため、空白区切りの緯度と経度はまとめて引用する。
const ameshUsage = `amesh: Displays rain cloud information
    Usage: go run ./cmd/cli amesh <place>
    Usage: go run ./cmd/cli amesh "<latitude> <longitude>"
Note: YAHOO_API_TOKEN environment variable must be set`

// main スタンドアロンモードで実行
func main() {
	if len(os.Args) < 2 {
		fmt.Println(ameshUsage)
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "amesh":
		if len(os.Args) < 3 {
			fmt.Println(ameshUsage)
			os.Exit(1)
		}

		place := os.Args[2]
		apiKey := os.Getenv("YAHOO_API_TOKEN")

		if apiKey == "" {
			panic(errors.Errorf("Please set YAHOO_API_TOKEN environment variable"))
		}

		ctx := context.Background()

		// 座標が直接提供された場合の解析
		location, err := amesh.ParseLocation(ctx, place, apiKey)
		if err != nil {
			panic(errors.Wrap(err, "Failed to amesh.ParseLocation"))
		}

		fmt.Printf(
			"Generating amesh image for %s (%.4f, %.4f)\n",
			location.PlaceName,
			location.Lat,
			location.Lng,
		)

		// amesh画像をメモリ上に作成
		imageReader, err := amesh.CreateImageReader(ctx, location)
		if err != nil {
			panic(errors.Wrap(err, "Failed to amesh.CreateImageReader"))
		}

		// ファイル名を生成
		fileName := amesh.GenerateFileName(location)

		// 地名から作ったファイル名でカレントディレクトリの外へ書き込まないよう、os.Rootで書き込み先を制限する
		root, err := os.OpenRoot(".")
		if err != nil {
			panic(errors.Wrap(err, "Failed to os.OpenRoot"))
		}
		defer func() {
			if closeErr := root.Close(); closeErr != nil {
				panic(errors.Wrap(closeErr, "Failed to Close"))
			}
		}()

		// ファイルに保存
		file, err := root.Create(fileName)
		if err != nil {
			panic(errors.Wrap(err, "Failed to root.Create"))
		}
		defer func(file *os.File) {
			if closeErr := file.Close(); closeErr != nil {
				panic(errors.Wrap(closeErr, "Failed to Close"))
			}
		}(file)

		if _, err := io.Copy(file, imageReader); err != nil {
			panic(errors.Wrap(err, "Failed to io.Copy"))
		}

		fmt.Printf("Amesh image saved to %s\n", fileName)
	default:
		panic(errors.Errorf("Unknown command: %s", command))
	}
}
