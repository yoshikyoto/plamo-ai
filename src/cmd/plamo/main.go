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
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr, configfile.LoadAPIKey, httpClient))
}

// run は引数を検証して CLI を実行し、終了コードを返します。
func run(ctx context.Context, arguments []string, output, errorOutput io.Writer, loadAPIKey func() (string, error), httpClient *http.Client) int {
	prompt, err := cli.ParsePrompt(arguments)
	if err != nil {
		_, _ = fmt.Fprintln(errorOutput, err)
		return 2
	}

	apiKey, err := loadAPIKey()
	if err == nil {
		apiClient := plamoapi.NewClient(httpClient, apiKey)
		chatService := service.New(apiClient)
		chatSession := session.New(chatService)
		err = cli.Run(ctx, output, chatSession, prompt)
	}
	if err != nil {
		var apiError *plamoapi.ChatAPIError
		if errors.As(err, &apiError) {
			_, _ = io.WriteString(errorOutput, apiError.Error())
		} else {
			_, _ = fmt.Fprintln(errorOutput, err)
		}
		return 1
	}
	return 0
}
