// Package plamoapi は PLaMo API との HTTP 通信を扱います。
package plamoapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/service"
)

const modelsURL = "https://api.platform.preferredai.jp/v1/models"

// Client は PLaMo API に Bearer 認証付きのリクエストを送信します。
type Client struct {
	httpClient *http.Client
	apiKey     string
}

// NewClient は指定された HTTP クライアントと API キーを使う Client を作成します。
func NewClient(httpClient *http.Client, apiKey string) *Client {
	return &Client{httpClient: httpClient, apiKey: apiKey}
}

// ListModels は利用可能なモデルを PLaMo API の応答順で返します。
// API が空の一覧を返した場合も取得は成功します。
func (client *Client) ListModels(ctx context.Context) ([]service.Model, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, modelsURL, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+client.apiKey)
	request.Header.Set("Accept", "application/json")

	response, err := client.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("PLaMo API からモデル一覧を取得できませんでした（%w）", err)
	}
	defer func() {
		_ = response.Body.Close()
	}()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("PLaMo API が HTTP %d を返しました", response.StatusCode)
	}

	var responseBody struct {
		Data []struct {
			ID      string `json:"id"`
			Created *int64 `json:"created"`
		} `json:"data"`
	}
	if err := json.NewDecoder(response.Body).Decode(&responseBody); err != nil {
		return nil, fmt.Errorf("PLaMo API の応答を読み込めませんでした（%w）", err)
	}
	if responseBody.Data == nil {
		return nil, errors.New("PLaMo API の応答にモデル一覧がありません")
	}

	models := make([]service.Model, 0, len(responseBody.Data))
	for _, model := range responseBody.Data {
		if model.ID == "" {
			return nil, errors.New("PLaMo API の応答に ID が空のモデルが含まれています")
		}
		models = append(models, service.Model{ID: model.ID, Created: model.Created})
	}
	return models, nil
}
