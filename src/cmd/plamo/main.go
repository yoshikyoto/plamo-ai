package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/plamoapi"
	"github.com/yoshikyoto/plamo-ai/src/internal/chat/service"
	"github.com/yoshikyoto/plamo-ai/src/internal/chat/session"
	"github.com/yoshikyoto/plamo-ai/src/internal/cli"
)

func main() {
	httpClient := &http.Client{Timeout: 10 * time.Second}
	if err := run(context.Background(), os.Stdout, os.Getenv("PLAMO_API_KEY"), httpClient); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, output io.Writer, apiKey string, httpClient *http.Client) error {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return errors.New("環境変数 PLAMO_API_KEY に PLaMo の API キーを設定してください")
	}

	apiClient := plamoapi.NewClient(httpClient, apiKey)
	chatService := service.New(apiClient)
	chatSession := session.New(chatService)
	return cli.Run(ctx, output, chatSession)
}
