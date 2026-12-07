// Command plamo は PLaMo を端末から利用するための CLI です。
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/configfile"
	"github.com/yoshikyoto/plamo-ai/src/internal/chat/plamoapi"
	"github.com/yoshikyoto/plamo-ai/src/internal/chat/service"
	"github.com/yoshikyoto/plamo-ai/src/internal/chat/session"
	"github.com/yoshikyoto/plamo-ai/src/internal/cli"
)

// main は CLI を起動し、処理の結果を終了コードとして返します。
func main() {
	httpClient := &http.Client{}
	modelStore := configfile.NewModelStore()
	os.Exit(runWithModelStore(context.Background(), os.Args[1:], os.Stdin, os.Stdout, os.Stderr, configfile.LoadAPIKey, modelStore, httpClient))
}

// run は引数を検証して CLI を実行し、終了コードを返します。
func run(ctx context.Context, arguments []string, input io.Reader, output, errorOutput io.Writer, loadAPIKey func() (string, error), httpClient *http.Client) int {
	return runWithModelStore(ctx, arguments, input, output, errorOutput, loadAPIKey, nil, httpClient)
}

// runWithModelStore はモデル設定ストアを指定して CLI を実行し、終了コードを返します。
func runWithModelStore(ctx context.Context, arguments []string, input io.Reader, output, errorOutput io.Writer, loadAPIKey func() (string, error), modelStore service.ModelStore, httpClient *http.Client) int {
	options, err := cli.ParseOptions(arguments)
	if err != nil {
		_, _ = fmt.Fprintln(errorOutput, err)
		return 2
	}

	apiKey, err := loadAPIKey()
	if err == nil {
		apiClient := plamoapi.NewClient(httpClient, apiKey)
		chatService := service.NewWithModelStore(apiClient, modelStore)
		chatSession := session.New(chatService)
		err = cli.Run(ctx, input, output, func(err error) {
			writeError(errorOutput, err)
		}, chatSession, options)
	}
	if err != nil {
		writeError(errorOutput, err)
		return 1
	}
	return 0
}

// writeError はチャット API のエラー本文をそのまま出力し、その他のエラーには改行を添えます。
func writeError(output io.Writer, err error) {
	var apiError *plamoapi.ChatAPIError
	if errors.As(err, &apiError) {
		_, _ = io.WriteString(output, apiError.Error())
		return
	}
	_, _ = fmt.Fprintln(output, err)
}
