// Command plamo は PLaMo を端末から利用するための CLI です。
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/configfile"
	"github.com/yoshikyoto/plamo-ai/src/internal/chat/plamoapi"
	"github.com/yoshikyoto/plamo-ai/src/internal/chat/service"
	"github.com/yoshikyoto/plamo-ai/src/internal/chat/session"
	"github.com/yoshikyoto/plamo-ai/src/internal/cli"
)

// main は CLI を起動し、処理の結果を終了コードとして返します。
func main() {
	httpClient := &http.Client{Timeout: 10 * time.Second}
	os.Exit(run(context.Background(), os.Stdout, os.Stderr, configfile.LoadAPIKey, httpClient))
}

// run は API キーを取得してモデル一覧を表示し、失敗時は原因を標準エラー出力に表示します。
func run(ctx context.Context, output, errorOutput io.Writer, loadAPIKey func() (string, error), httpClient *http.Client) int {
	apiKey, err := loadAPIKey()
	if err == nil {
		apiClient := plamoapi.NewClient(httpClient, apiKey)
		chatService := service.New(apiClient)
		chatSession := session.New(chatService)
		err = cli.Run(ctx, output, chatSession)
	}
	if err != nil {
		_, _ = fmt.Fprintln(errorOutput, err)
		return 1
	}
	return 0
}
