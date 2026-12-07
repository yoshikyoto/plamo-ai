package plamoapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const chatCompletionsURL = "https://api.platform.preferredai.jp/v1/chat/completions"

// ChatAPIError は Chat Completions API が返したエラー本文を保持します。
type ChatAPIError struct {
	body string
}

// Error は API のエラー本文をそのまま返します。
func (err *ChatAPIError) Error() string {
	return err.body
}

// chatMessage は Chat Completions API に送る 1 件のメッセージです。
type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// chatRequest は通常チャットに必要なパラメータを保持します。
type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
	Stream   bool          `json:"stream"`
}

// SendMessage はユーザーのプロンプトを 1 件送り、最初の応答のテキストを返します。
func (client *Client) SendMessage(ctx context.Context, modelID, prompt string) (string, error) {
	requestBody, err := json.Marshal(chatRequest{
		Model:    modelID,
		Messages: []chatMessage{{Role: "user", Content: prompt}},
		Stream:   false,
	})
	if err != nil {
		return "", fmt.Errorf("チャットのリクエストを作成できませんでした（%w）", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, chatCompletionsURL, bytes.NewReader(requestBody))
	if err != nil {
		return "", fmt.Errorf("チャットのリクエストを作成できませんでした（%w）", err)
	}
	request.Header.Set("Authorization", "Bearer "+client.apiKey)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")

	response, err := client.httpClient.Do(request)
	if err != nil {
		return "", fmt.Errorf("PLaMo API にチャットを送信できませんでした（%w）", err)
	}
	defer func() {
		_ = response.Body.Close()
	}()
	if response.StatusCode != http.StatusOK {
		return "", readChatError(response)
	}

	var responseBody struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(response.Body).Decode(&responseBody); err != nil {
		return "", fmt.Errorf("PLaMo API のチャット応答を読み込めませんでした（%w）", err)
	}
	if len(responseBody.Choices) == 0 || strings.TrimSpace(responseBody.Choices[0].Message.Content) == "" {
		return "", errors.New("PLaMo API のチャット応答にテキストがありません")
	}
	return responseBody.Choices[0].Message.Content, nil
}

// readChatError は API がエラー本文を返した場合に、その内容をそのまま返します。
func readChatError(response *http.Response) error {
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("PLaMo API が HTTP %d を返しましたが、エラー本文を読み込めませんでした（%w）", response.StatusCode, err)
	}
	if len(body) == 0 {
		return fmt.Errorf("PLaMo API が HTTP %d を返しました", response.StatusCode)
	}
	return &ChatAPIError{body: string(body)}
}
