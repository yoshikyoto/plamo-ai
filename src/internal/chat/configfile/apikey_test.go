package configfile

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestLoadAPIKeyPrefersEnvironment は環境変数のキーがそのまま返ることを確認します。
func TestLoadAPIKeyPrefersEnvironment(t *testing.T) {
	t.Setenv("PLAMO_API_KEY", "environment-key")

	apiKey, err := LoadAPIKey()
	if err != nil || apiKey != "environment-key" {
		t.Fatalf("LoadAPIKey() = %q, %v; want the environment key", apiKey, err)
	}
}

// TestLoadAPIKeyFromFile は保存済みキーの読み込みと、設定や権限に問題がある場合の案内を確認します。
func TestLoadAPIKeyFromFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file permissions require POSIX permission bits")
	}

	tests := []struct {
		name           string
		environmentKey string
		directoryMode  fs.FileMode
		fileMode       fs.FileMode
		fileContents   string
		wantKey        string
		wantError      string
	}{
		{
			name:           "environment key overrides saved key",
			environmentKey: "environment-key",
			directoryMode:  0o700,
			fileMode:       0o600,
			fileContents:   "saved-key",
			wantKey:        "environment-key",
		},
		{
			name:          "saved key with trailing newline",
			directoryMode: 0o700,
			fileMode:      0o600,
			fileContents:  "saved-key\n",
			wantKey:       "saved-key",
		},
		{
			name:          "read-only key with CRLF",
			directoryMode: 0o700,
			fileMode:      0o400,
			fileContents:  "saved-key\r\n",
			wantKey:       "saved-key",
		},
		{
			name:      "missing directory",
			wantError: "PLAMO_API_KEY",
		},
		{
			name:          "missing file",
			directoryMode: 0o700,
			wantError:     "PLAMO_API_KEY",
		},
		{
			name:          "empty key",
			directoryMode: 0o700,
			fileMode:      0o600,
			fileContents:  "\n",
			wantError:     "PLAMO_API_KEY",
		},
		{
			name:          "group can access directory",
			directoryMode: 0o750,
			fileMode:      0o600,
			fileContents:  "saved-key",
			wantError:     "0700",
		},
		{
			name:          "others can read key file",
			directoryMode: 0o700,
			fileMode:      0o644,
			fileContents:  "saved-key",
			wantError:     "0600",
		},
		{
			name:          "multiple lines",
			directoryMode: 0o700,
			fileMode:      0o600,
			fileContents:  "saved-key\nsecond-line\n",
			wantError:     "1 行",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			homeDirectory := t.TempDir()
			configDirectory := filepath.Join(homeDirectory, ".plamo")
			if test.directoryMode != 0 {
				if err := os.Mkdir(configDirectory, 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.Chmod(configDirectory, test.directoryMode); err != nil {
					t.Fatal(err)
				}
			}
			if test.fileMode != 0 {
				keyPath := filepath.Join(configDirectory, "api_key.txt")
				if err := os.WriteFile(keyPath, []byte(test.fileContents), 0o600); err != nil {
					t.Fatal(err)
				}
				if err := os.Chmod(keyPath, test.fileMode); err != nil {
					t.Fatal(err)
				}
			}

			apiKey, err := loadAPIKey(test.environmentKey, func() (string, error) {
				if test.environmentKey != "" {
					t.Fatal("the home directory was looked up despite an environment key")
				}
				return homeDirectory, nil
			})
			if apiKey != test.wantKey {
				t.Errorf("key = %q, want %q", apiKey, test.wantKey)
			}
			if test.wantError == "" {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("error = %v, want it to contain %q", err, test.wantError)
			}
			if strings.Contains(err.Error(), "saved-key") {
				t.Error("error contains the API key")
			}
		})
	}
}
