package main

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

// unreadInput は単発実行が標準入力を読み取った場合にテストを失敗させます。
type unreadInput struct {
	t *testing.T
}

// Read は標準入力が読み取られたことを報告します。
func (input unreadInput) Read([]byte) (int, error) {
	input.t.Fatal("single prompt read from stdin")
	return 0, io.EOF
}

// TestRunSinglePrompt は単発実行の API 呼び出し、出力先、終了コードを確認します。
func TestRunSinglePrompt(t *testing.T) {
	const prompt = "  JSON とはなんですか  "
	const apiErrorBody = `{"error":"Too many requests"}`
	tests := []struct {
		name         string
		statusCode   int
		body         string
		wantOutput   string
		wantError    string
		wantExitCode int
	}{
		{
			name:       "prints only the response to stdout",
			statusCode: http.StatusOK,
			body:       `{"choices":[{"message":{"content":"JSON はテキスト形式です。"}}]}`,
			wantOutput: "JSON はテキスト形式です。\n",
		},
		{
			name:       "keeps the response's trailing newline",
			statusCode: http.StatusOK,
			body:       `{"choices":[{"message":{"content":"JSON はテキスト形式です。\n"}}]}`,
			wantOutput: "JSON はテキスト形式です。\n",
		},
		{
			name:         "prints the API error body verbatim to stderr",
			statusCode:   http.StatusTooManyRequests,
			body:         apiErrorBody,
			wantError:    apiErrorBody,
			wantExitCode: 1,
		},
		{
			name:         "reports a response without text",
			statusCode:   http.StatusOK,
			body:         `{"choices":[]}`,
			wantError:    "PLaMo API のチャット応答にテキストがありません\n",
			wantExitCode: 1,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var requests []string
			httpClient := &http.Client{Transport: transportFunc(func(request *http.Request) (*http.Response, error) {
				requestTarget := request.Method + " " + request.URL.Path
				requests = append(requests, requestTarget)
				if request.Header.Get("Authorization") != "Bearer test-api-key" {
					t.Error("request did not use the configured API key")
				}
				switch requestTarget {
				case "GET /v1/models":
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(`{"data":[{"id":"older","created":1},{"id":"latest","created":2}]}`)),
					}, nil
				case "POST /v1/chat/completions":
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
					if body.Model != "latest" || len(body.Messages) != 1 || body.Messages[0].Content != prompt {
						t.Errorf("request body = %+v, want the latest model and the supplied prompt", body)
					}
					return &http.Response{
						StatusCode: test.statusCode,
						Body:       io.NopCloser(strings.NewReader(test.body)),
					}, nil
				default:
					t.Fatalf("unexpected API request: %s", requestTarget)
					return nil, nil
				}
			})}
			loadAPIKey := func() (string, error) {
				return "test-api-key", nil
			}

			var output, errorOutput strings.Builder
			exitCode := run(t.Context(), []string{prompt}, unreadInput{t}, &output, &errorOutput, loadAPIKey, httpClient)
			if !slices.Equal(requests, []string{"GET /v1/models", "POST /v1/chat/completions"}) {
				t.Errorf("requests = %v, want one model request followed by one chat request", requests)
			}
			if exitCode != test.wantExitCode || output.String() != test.wantOutput || errorOutput.String() != test.wantError {
				t.Errorf("got exit %d, stdout %q, stderr %q; want exit %d, stdout %q, stderr %q",
					exitCode, output.String(), errorOutput.String(), test.wantExitCode, test.wantOutput, test.wantError)
			}
		})
	}
}

// TestRunRejectsInvalidPrompts は不正な引数を API に通信する前に検出することを確認します。
func TestRunRejectsInvalidPrompts(t *testing.T) {
	tests := []struct {
		name      string
		arguments []string
		wantError string
	}{
		{name: "empty prompt", arguments: []string{""}, wantError: "プロンプトを入力してください"},
		{name: "whitespace prompt", arguments: []string{" \t　"}, wantError: "プロンプトを入力してください"},
		{name: "multiple arguments", arguments: []string{"こんにちは", "世界"}, wantError: `plamo "こんにちは 世界"`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			loadAPIKey := func() (string, error) {
				t.Fatal("loaded the API key before rejecting invalid arguments")
				return "", nil
			}
			var output, errorOutput strings.Builder
			exitCode := run(t.Context(), test.arguments, unreadInput{t}, &output, &errorOutput, loadAPIKey, nil)
			if exitCode != 2 || output.Len() != 0 || !strings.Contains(errorOutput.String(), test.wantError) {
				t.Errorf("got exit %d, stdout %q, stderr %q; want exit 2, empty stdout, stderr containing %q",
					exitCode, output.String(), errorOutput.String(), test.wantError)
			}
		})
	}
}
