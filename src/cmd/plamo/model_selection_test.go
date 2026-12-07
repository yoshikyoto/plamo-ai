package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/configfile"
)

// TestRunUsesSavedModelConfig は config.toml の保存済みモデル復元・フォールバック・警告出力を確認します。
func TestRunUsesSavedModelConfig(t *testing.T) {
	const modelsBody = `{"data":[{"id":"plamo-2.1-prime","created":100},{"id":"plamo-3.1-prime","created":200}]}`

	tests := []struct {
		name              string
		arguments         []string
		configContents    string
		writeConfig       bool
		wantModelID       string
		wantStdout        string
		wantWarningSubstr string
	}{
		{
			name:           "interactive uses saved model",
			configContents: "model = \"plamo-2.1-prime\"\n",
			writeConfig:    true,
			wantModelID:    "plamo-2.1-prime",
			wantStdout:     "モデル plamo-2.1-prime\n",
		},
		{
			name:           "single prompt uses saved model",
			arguments:      []string{"こんにちは"},
			configContents: "model = \"plamo-2.1-prime\"\n",
			writeConfig:    true,
			wantModelID:    "plamo-2.1-prime",
			wantStdout:     "応答\n",
		},
		{
			name:           "missing saved model falls back to latest without warning",
			configContents: "model = \"plamo-retired\"\n",
			writeConfig:    true,
			wantModelID:    "plamo-3.1-prime",
			wantStdout:     "モデル plamo-3.1-prime\n",
		},
		{
			name:              "invalid toml warns and falls back to latest",
			configContents:    "model = [broken\n",
			writeConfig:       true,
			wantModelID:       "plamo-3.1-prime",
			wantStdout:        "モデル plamo-3.1-prime\n",
			wantWarningSubstr: "設定ファイルを読み込めなかったため",
		},
		{
			name:        "no config file uses latest and does not create config",
			wantModelID: "plamo-3.1-prime",
			wantStdout:  "モデル plamo-3.1-prime\n",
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

			httpClient := &http.Client{Transport: transportFunc(func(request *http.Request) (*http.Response, error) {
				if request.Method == http.MethodGet && request.URL.Path == "/v1/models" {
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(modelsBody)),
					}, nil
				}
				if request.Method == http.MethodPost && request.URL.Path == "/v1/chat/completions" {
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
				}
				t.Fatalf("unexpected API request: %s %s", request.Method, request.URL)
				return nil, nil
			})}

			loadAPIKey := func() (string, error) { return "test-key", nil }
			var output, errorOutput strings.Builder
			exitCode := runWithModelStore(
				t.Context(),
				testCase.arguments,
				strings.NewReader(""),
				&output,
				&errorOutput,
				loadAPIKey,
				configfile.NewModelStore(),
				httpClient,
			)
			if exitCode != 0 {
				t.Fatalf("exit code = %d, stderr = %q", exitCode, errorOutput.String())
			}
			if output.String() != testCase.wantStdout {
				t.Errorf("stdout = %q, want %q", output.String(), testCase.wantStdout)
			}
			if testCase.wantWarningSubstr == "" {
				if errorOutput.Len() != 0 {
					t.Errorf("stderr = %q, want empty", errorOutput.String())
				}
			} else if !strings.Contains(errorOutput.String(), testCase.wantWarningSubstr) {
				t.Errorf("stderr = %q, want it to contain %q", errorOutput.String(), testCase.wantWarningSubstr)
			}

			if !testCase.writeConfig {
				_, statErr := os.Stat(configPath)
				if !os.IsNotExist(statErr) {
					t.Errorf("config.toml should not be created on startup, stat err = %v", statErr)
				}
			}
		})
	}
}

// TestRunInteractivePipeRejectsModelCommand は非端末入力で /model がエラーになり後続処理が続くことを確認します。
func TestRunInteractivePipeRejectsModelCommand(t *testing.T) {
	chatCalls := 0
	httpClient := &http.Client{Transport: transportFunc(func(request *http.Request) (*http.Response, error) {
		if request.Method == http.MethodGet && request.URL.Path == "/v1/models" {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"data":[{"id":"plamo-3.1-prime","created":200}]}`)),
			}, nil
		}
		if request.Method == http.MethodPost && request.URL.Path == "/v1/chat/completions" {
			chatCalls++
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"応答"}}]}`)),
			}, nil
		}
		t.Fatalf("unexpected API request: %s %s", request.Method, request.URL)
		return nil, nil
	})}

	loadAPIKey := func() (string, error) { return "test-key", nil }
	var output, errorOutput strings.Builder
	exitCode := run(t.Context(), nil, strings.NewReader("/model\nこんにちは\n"), &output, &errorOutput, loadAPIKey, httpClient)
	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0", exitCode)
	}
	if chatCalls != 1 {
		t.Errorf("chatCalls = %d, want 1", chatCalls)
	}
	if output.String() != "モデル plamo-3.1-prime\n応答\n" {
		t.Errorf("stdout = %q, want model header and one reply", output.String())
	}
	if !strings.Contains(errorOutput.String(), "/model コマンドは端末の対話画面でのみ利用できます") {
		t.Errorf("stderr = %q, want /model non-TTY error", errorOutput.String())
	}
}
