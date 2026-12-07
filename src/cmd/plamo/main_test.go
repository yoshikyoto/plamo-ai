package main

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/configfile"
)

// transportFunc はテスト用の関数を http.RoundTripper として使うための型です。
type transportFunc func(*http.Request) (*http.Response, error)

// RoundTrip はテストで指定した関数にリクエストを渡します。
func (transport transportFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

// TestRun は CLI の終了コード、対話開始時のモデル ID、エラーの出力先を確認します。
func TestRun(t *testing.T) {
	const testAPIKey = "test-api-key"
	t.Setenv("PLAMO_API_KEY", testAPIKey)

	tests := []struct {
		name           string
		arguments      []string
		statusCode     int
		body           string
		keyError       error
		wantOutput     string
		wantError      string
		wantExitCode   int
		wantCallsToAPI int
	}{
		{
			name:           "prints the selected model before reading input",
			statusCode:     http.StatusOK,
			body:           `{"data":[{"id":"model-z","created":1},{"id":"model-a","created":2}]}`,
			wantOutput:     "モデル model-a\n",
			wantCallsToAPI: 1,
		},
		{
			name:           "empty list fails with no stdout output",
			statusCode:     http.StatusOK,
			body:           `{"data":[]}`,
			wantError:      "モデル一覧が空です",
			wantExitCode:   1,
			wantCallsToAPI: 1,
		},
		{
			name:           "list without creation times fails with no stdout output",
			statusCode:     http.StatusOK,
			body:           `{"data":[{"id":"missing"},{"id":"null","created":null}]}`,
			wantError:      "全モデルに作成時刻（created）がありません",
			wantExitCode:   1,
			wantCallsToAPI: 1,
		},
		{
			name:           "reports HTTP status on error",
			statusCode:     http.StatusUnauthorized,
			body:           `{"error":{"message":"Rejected test-api-key"}}`,
			wantError:      "HTTP 401",
			wantExitCode:   1,
			wantCallsToAPI: 1,
		},
		{
			name:         "reports missing key before contacting API",
			keyError:     errors.New("PLAMO_API_KEY を設定するか、~/.plamo/api_key.txt に API キーを 1 行で保存してください"),
			wantError:    "PLAMO_API_KEY",
			wantExitCode: 1,
		},
		{
			name:         "single prompt reports missing key before contacting API",
			arguments:    []string{"JSON とはなんですか"},
			keyError:     errors.New("PLAMO_API_KEY を設定するか、~/.plamo/api_key.txt に API キーを 1 行で保存してください"),
			wantError:    "PLAMO_API_KEY",
			wantExitCode: 1,
		},
		{
			name:         "reports unsafe permissions before contacting API",
			keyError:     errors.New("~/.plamo/api_key.txt の権限を 0600 に変更してください"),
			wantError:    "0600",
			wantExitCode: 1,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			loadAPIKey := configfile.LoadAPIKey
			if test.keyError != nil {
				loadAPIKey = func() (string, error) {
					return "", test.keyError
				}
			}
			callsToAPI := 0
			httpClient := &http.Client{Transport: transportFunc(func(request *http.Request) (*http.Response, error) {
				if test.wantCallsToAPI == 0 {
					t.Fatal("sent a request after failing to load an API key")
				}
				callsToAPI++
				if authorization := request.Header.Get("Authorization"); authorization != "Bearer "+testAPIKey {
					t.Error("Authorization does not use the configured API key")
				}
				return &http.Response{
					StatusCode: test.statusCode,
					Body:       io.NopCloser(strings.NewReader(test.body)),
				}, nil
			})}

			var output, errorOutput strings.Builder
			exitCode := run(t.Context(), test.arguments, strings.NewReader(""), &output, &errorOutput, loadAPIKey, httpClient)
			if exitCode != test.wantExitCode {
				t.Errorf("exit code = %d, want %d", exitCode, test.wantExitCode)
			}
			if callsToAPI != test.wantCallsToAPI {
				t.Errorf("API calls = %d, want %d", callsToAPI, test.wantCallsToAPI)
			}
			if output.String() != test.wantOutput {
				t.Errorf("stdout = %q, want %q", output.String(), test.wantOutput)
			}
			if strings.Contains(errorOutput.String(), testAPIKey) {
				t.Fatal("stderr contains the API key")
			}
			if test.wantError == "" {
				if errorOutput.Len() != 0 {
					t.Errorf("stderr = %q, want no output", errorOutput.String())
				}
			} else if !strings.Contains(errorOutput.String(), test.wantError) {
				t.Errorf("stderr = %q, want it to contain %q", errorOutput.String(), test.wantError)
			}
		})
	}
}
