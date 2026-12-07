package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/configfile"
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
		{name: "model without prompt", arguments: []string{"--model", "plamo-2.1-prime"}, wantError: "単発実行"},
		{name: "short model without prompt", arguments: []string{"-m", "plamo-2.1-prime"}, wantError: "単発実行"},
		{name: "model without value", arguments: []string{"--model"}, wantError: "引数の指定が正しくありません"},
		{name: "empty model value", arguments: []string{"--model", "", "こんにちは"}, wantError: "--model にはモデル ID を指定してください"},
		{name: "unknown flag", arguments: []string{"--unknown", "こんにちは"}, wantError: "引数の指定が正しくありません"},
		{name: "model after prompt", arguments: []string{"こんにちは", "--model", "plamo-2.1-prime"}, wantError: `plamo "こんにちは 世界"`},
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

// TestRunSinglePromptWithModelOption は --model / -m 指定時の動作・config.toml 非反映・未知モデルエラーを確認します。
func TestRunSinglePromptWithModelOption(t *testing.T) {
	const modelsBody = `{"data":[{"id":"plamo-2.1-prime","created":100},{"id":"plamo-3.1-prime","created":200}]}`

	tests := []struct {
		name           string
		arguments      []string
		configContents string
		writeConfig    bool
		wantModelID    string
		wantRequests   []string
		wantExitCode   int
		wantStdout     string
		wantErrContain string
	}{
		{
			name:           "uses --model option and leaves saved config untouched",
			arguments:      []string{"--model", "plamo-2.1-prime", "こんにちは"},
			configContents: "model = \"plamo-3.1-prime\"\n",
			writeConfig:    true,
			wantModelID:    "plamo-2.1-prime",
			wantRequests:   []string{"GET /v1/models", "POST /v1/chat/completions"},
			wantExitCode:   0,
			wantStdout:     "応答\n",
		},
		{
			name:         "uses -m option without creating config file",
			arguments:    []string{"-m", "plamo-2.1-prime", "こんにちは"},
			wantModelID:  "plamo-2.1-prime",
			wantRequests: []string{"GET /v1/models", "POST /v1/chat/completions"},
			wantExitCode: 0,
			wantStdout:   "応答\n",
		},
		{
			name:           "uses --model= form and ignores broken config without warning",
			arguments:      []string{"--model=plamo-2.1-prime", "こんにちは"},
			configContents: "model = [broken\n",
			writeConfig:    true,
			wantModelID:    "plamo-2.1-prime",
			wantRequests:   []string{"GET /v1/models", "POST /v1/chat/completions"},
			wantExitCode:   0,
			wantStdout:     "応答\n",
		},
		{
			name:           "fails with exit code 1 when specified model does not exist",
			arguments:      []string{"--model", "plamo-unknown", "こんにちは"},
			wantRequests:   []string{"GET /v1/models"},
			wantExitCode:   1,
			wantErrContain: "plamo-unknown",
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			homeDirectory := t.TempDir()
			t.Setenv("HOME", homeDirectory)

			configPath := filepath.Join(homeDirectory, ".plamo", "config.toml")
			if testCase.writeConfig {
				err := os.MkdirAll(filepath.Dir(configPath), 0o700)
				if err != nil {
					t.Fatal(err)
				}
				err = os.WriteFile(configPath, []byte(testCase.configContents), 0o600)
				if err != nil {
					t.Fatal(err)
				}
			}

			var requests []string
			httpClient := &http.Client{Transport: transportFunc(func(request *http.Request) (*http.Response, error) {
				requestTarget := request.Method + " " + request.URL.Path
				requests = append(requests, requestTarget)
				switch requestTarget {
				case "GET /v1/models":
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(modelsBody)),
					}, nil
				case "POST /v1/chat/completions":
					defer func() {
						_ = request.Body.Close()
					}()
					var body struct {
						Model string `json:"model"`
					}
					err := json.NewDecoder(request.Body).Decode(&body)
					if err != nil {
						t.Fatal(err)
					}
					if body.Model != testCase.wantModelID {
						t.Errorf("chat request model = %q, want %q", body.Model, testCase.wantModelID)
					}
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"応答"}}]}`)),
					}, nil
				default:
					t.Fatalf("unexpected API request: %s", requestTarget)
					return nil, nil
				}
			})}

			loadAPIKey := func() (string, error) { return "test-api-key", nil }
			var output, errorOutput strings.Builder
			exitCode := runWithModelStore(
				t.Context(),
				testCase.arguments,
				unreadInput{t},
				&output,
				&errorOutput,
				loadAPIKey,
				configfile.NewModelStore(),
				httpClient,
			)

			if !slices.Equal(requests, testCase.wantRequests) {
				t.Errorf("requests = %v, want %v", requests, testCase.wantRequests)
			}
			if exitCode != testCase.wantExitCode {
				t.Errorf("exit code = %d, want %d (stderr = %q)", exitCode, testCase.wantExitCode, errorOutput.String())
			}
			if output.String() != testCase.wantStdout {
				t.Errorf("stdout = %q, want %q", output.String(), testCase.wantStdout)
			}
			if testCase.wantErrContain == "" {
				if errorOutput.Len() != 0 {
					t.Errorf("stderr = %q, want empty", errorOutput.String())
				}
			} else if !strings.Contains(errorOutput.String(), testCase.wantErrContain) {
				t.Errorf("stderr = %q, want substring %q", errorOutput.String(), testCase.wantErrContain)
			}

			if testCase.writeConfig {
				afterBytes, err := os.ReadFile(configPath)
				if err != nil {
					t.Fatalf("failed to read config.toml: %v", err)
				}
				if string(afterBytes) != testCase.configContents {
					t.Errorf("config.toml changed to %q, want %q", string(afterBytes), testCase.configContents)
				}
			} else {
				_, statErr := os.Stat(configPath)
				if !os.IsNotExist(statErr) {
					t.Errorf("config.toml should not be created, stat err = %v", statErr)
				}
			}
		})
	}
}
