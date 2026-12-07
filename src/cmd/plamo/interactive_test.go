package main

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

// TestRunInteractivePipe は行入力での送受信、エラー後の再送信、EOF を確認します。
func TestRunInteractivePipe(t *testing.T) {
	const apiErrorBody = `{"error":"Too many requests"}` + "\n"
	var prompts []string
	httpClient := &http.Client{Transport: transportFunc(func(request *http.Request) (*http.Response, error) {
		if request.Method == http.MethodGet && request.URL.Path == "/v1/models" {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"data":[{"id":"latest","created":2}]}`)),
			}, nil
		}
		if request.Method != http.MethodPost || request.URL.Path != "/v1/chat/completions" {
			t.Fatalf("unexpected API request: %s %s", request.Method, request.URL)
		}
		defer func() {
			_ = request.Body.Close()
		}()
		var body struct {
			Model    string `json:"model"`
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.Model != "latest" || len(body.Messages) != 1 {
			t.Fatalf("request body = %+v, want latest model and one message", body)
		}
		prompt := body.Messages[0].Content
		prompts = append(prompts, prompt)
		var statusCode int
		var responseBody string
		switch prompt {
		case "  最初の質問  ":
			statusCode, responseBody = http.StatusOK, `{"choices":[{"message":{"content":"最初の応答"}}]}`
		case "制限に達する質問":
			statusCode, responseBody = http.StatusTooManyRequests, apiErrorBody
		case "テキストのない応答を返す質問":
			statusCode, responseBody = http.StatusOK, `{"choices":[]}`
		case "改行のない最後の質問":
			statusCode, responseBody = http.StatusOK, `{"choices":[{"message":{"content":"最後の応答"}}]}`
		default:
			t.Fatalf("unexpected prompt: %q", prompt)
		}
		return &http.Response{StatusCode: statusCode, Body: io.NopCloser(strings.NewReader(responseBody))}, nil
	})}
	input := strings.NewReader("\n\t　\n  最初の質問  \r\n制限に達する質問\nテキストのない応答を返す質問\n改行のない最後の質問")
	loadAPIKey := func() (string, error) { return "test-key", nil }
	var output, errorOutput strings.Builder
	exitCode := run(t.Context(), nil, input, &output, &errorOutput, loadAPIKey, httpClient)
	wantPrompts := []string{"  最初の質問  ", "制限に達する質問", "テキストのない応答を返す質問", "改行のない最後の質問"}
	if !slices.Equal(prompts, wantPrompts) {
		t.Errorf("prompts = %q, want %q", prompts, wantPrompts)
	}
	if exitCode != 0 || output.String() != "モデル latest\n最初の応答\n最後の応答\n" {
		t.Errorf("exit = %d, stdout = %q, want successful replies and exit 0", exitCode, output.String())
	}
	wantError := apiErrorBody + "PLaMo API のチャット応答にテキストがありません\n"
	if errorOutput.String() != wantError {
		t.Errorf("stderr = %q, want %q", errorOutput.String(), wantError)
	}
}

// TestRunInteractiveExitCommands は終了コマンドを受け取ると入力を終了することを確認します。
func TestRunInteractiveExitCommands(t *testing.T) {
	for _, command := range []string{"/exit", "/quit"} {
		t.Run(command, func(t *testing.T) {
			httpClient := &http.Client{Transport: transportFunc(func(request *http.Request) (*http.Response, error) {
				if request.URL.Path != "/v1/models" {
					t.Fatalf("unexpected API request: %s", request.URL)
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{"data":[{"id":"latest","created":2}]}`)),
				}, nil
			})}
			var output, errorOutput strings.Builder
			input := strings.NewReader(command + "\nこの入力は処理しない\n")
			loadAPIKey := func() (string, error) { return "test-key", nil }
			exitCode := run(t.Context(), nil, input, &output, &errorOutput, loadAPIKey, httpClient)
			if exitCode != 0 || errorOutput.Len() != 0 || output.String() != "モデル latest\n" {
				t.Errorf("exit = %d, stdout = %q, stderr = %q", exitCode, output.String(), errorOutput.String())
			}
		})
	}
}
