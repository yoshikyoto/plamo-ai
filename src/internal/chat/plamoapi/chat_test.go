package plamoapi_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/plamoapi"
)

// TestSendMessageRequest は認証と JSON リクエスト、最初の応答テキストの取り出し方を検証します。
func TestSendMessageRequest(t *testing.T) {
	const prompt = "\"JSON\" とは何ですか？\n例も挙げてください。"
	httpClient := &http.Client{Transport: transportFunc(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodPost || request.URL.String() != "https://api.platform.preferredai.jp/v1/chat/completions" {
			t.Fatalf("unexpected request: %s %s", request.Method, request.URL)
		}
		if request.Header.Get("Authorization") != "Bearer test-key" || request.Header.Get("Content-Type") != "application/json" {
			t.Error("chat request did not use Bearer authentication and JSON content type")
		}
		defer func() {
			_ = request.Body.Close()
		}()
		var body struct {
			Model    string `json:"model"`
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
			Stream *bool `json:"stream"`
		}
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.Model != "selected-model" || body.Stream == nil || *body.Stream {
			t.Errorf("request must use the selected model and explicitly set stream to false: %+v", body)
		}
		if len(body.Messages) != 1 || body.Messages[0].Role != "user" || body.Messages[0].Content != prompt {
			t.Errorf("messages = %+v, want one user message containing %q", body.Messages, prompt)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"  最初の応答\n"}},{"message":{"content":"2 件目の応答"}}]}`)),
		}, nil
	})}
	client := plamoapi.NewClient(httpClient, "test-key")
	response, err := client.SendMessage(t.Context(), "selected-model", prompt)
	if err != nil {
		t.Fatal(err)
	}
	if response != "  最初の応答\n" {
		t.Errorf("response = %q, want the first response including whitespace", response)
	}
}

// TestSendMessageResponseErrors は API のエラー本文とテキスト欠損時の扱いを検証します。
func TestSendMessageResponseErrors(t *testing.T) {
	const errorBody = "{\n  \"error\": \"too many requests\"\n}\n"
	const missingText = "PLaMo API のチャット応答にテキストがありません"
	tests := []struct {
		name       string
		statusCode int
		body       string
		wantError  string
	}{
		{name: "preserves the API error body", statusCode: http.StatusTooManyRequests, body: errorBody, wantError: errorBody},
		{name: "reports status if the API error has no body", statusCode: http.StatusBadGateway, wantError: "PLaMo API が HTTP 502 を返しました"},
		{name: "no choices", statusCode: http.StatusOK, body: `{"choices":[]}`, wantError: missingText},
		{name: "null content", statusCode: http.StatusOK, body: `{"choices":[{"message":{"content":null}}]}`, wantError: missingText},
		{name: "blank content", statusCode: http.StatusOK, body: `{"choices":[{"message":{"content":" \n"}}]}`, wantError: missingText},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			httpClient := &http.Client{Transport: transportFunc(func(request *http.Request) (*http.Response, error) {
				_ = request.Body.Close()
				return &http.Response{
					StatusCode: test.statusCode,
					Body:       io.NopCloser(strings.NewReader(test.body)),
				}, nil
			})}
			client := plamoapi.NewClient(httpClient, "test-key")
			response, err := client.SendMessage(t.Context(), "selected-model", "prompt")
			if err == nil || err.Error() != test.wantError || response != "" {
				t.Errorf("SendMessage returned %q, %v, want empty response and %q", response, err, test.wantError)
			}
		})
	}
}

// TestSendMessageTransportError は通信失敗時に原因が失われないことを検証します。
func TestSendMessageTransportError(t *testing.T) {
	transportError := errors.New("connection refused")
	httpClient := &http.Client{Transport: transportFunc(func(request *http.Request) (*http.Response, error) {
		_ = request.Body.Close()
		return nil, transportError
	})}
	client := plamoapi.NewClient(httpClient, "test-key")
	response, err := client.SendMessage(t.Context(), "selected-model", "prompt")
	if !errors.Is(err, transportError) || response != "" {
		t.Errorf("SendMessage returned %q, %v, want empty response and %v", response, err, transportError)
	}
}
