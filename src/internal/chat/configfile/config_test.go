package configfile

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestModelStoreLoadSelectedModel は config.toml からのモデル読み込みと異常系の動作を確認します。
func TestModelStoreLoadSelectedModel(t *testing.T) {
	tests := []struct {
		name            string
		setup           func(t *testing.T, homeDirectory string)
		wantModelID     string
		wantErrorSubstr string
	}{
		{
			name:        "missing config directory returns empty",
			wantModelID: "",
		},
		{
			name: "missing config file returns empty",
			setup: func(t *testing.T, homeDirectory string) {
				t.Helper()
				configDirectory := filepath.Join(homeDirectory, ".plamo")
				err := os.Mkdir(configDirectory, 0o700)
				if err != nil {
					t.Fatal(err)
				}
			},
			wantModelID: "",
		},
		{
			name: "valid config returns saved model",
			setup: func(t *testing.T, homeDirectory string) {
				t.Helper()
				writeTestConfigFile(t, homeDirectory, "model = \"plamo-3.1-prime\"\n")
			},
			wantModelID: "plamo-3.1-prime",
		},
		{
			name: "empty config returns empty model",
			setup: func(t *testing.T, homeDirectory string) {
				t.Helper()
				writeTestConfigFile(t, homeDirectory, "")
			},
			wantModelID: "",
		},
		{
			name: "unknown keys without model returns empty",
			setup: func(t *testing.T, homeDirectory string) {
				t.Helper()
				writeTestConfigFile(t, homeDirectory, "other = \"value\"\n")
			},
			wantModelID: "",
		},
		{
			name: "invalid toml syntax returns error",
			setup: func(t *testing.T, homeDirectory string) {
				t.Helper()
				writeTestConfigFile(t, homeDirectory, "model = [unterminated\n")
			},
			wantErrorSubstr: "解析できませんでした",
		},
		{
			name: "non-string model value returns error",
			setup: func(t *testing.T, homeDirectory string) {
				t.Helper()
				writeTestConfigFile(t, homeDirectory, "model = 123\n")
			},
			wantErrorSubstr: "解析できませんでした",
		},
		{
			name: "config path as directory returns error",
			setup: func(t *testing.T, homeDirectory string) {
				t.Helper()
				configPath := filepath.Join(homeDirectory, ".plamo", "config.toml")
				err := os.MkdirAll(configPath, 0o700)
				if err != nil {
					t.Fatal(err)
				}
			},
			wantErrorSubstr: "通常ファイル",
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			homeDirectory := t.TempDir()
			if testCase.setup != nil {
				testCase.setup(t, homeDirectory)
			}

			store := &ModelStore{
				userHomeDirectory: func() (string, error) {
					return homeDirectory, nil
				},
			}

			modelID, err := store.LoadSelectedModel()
			if testCase.wantErrorSubstr == "" {
				if err != nil {
					t.Fatalf("LoadSelectedModel() error = %v, want nil", err)
				}
				if modelID != testCase.wantModelID {
					t.Errorf("LoadSelectedModel() = %q, want %q", modelID, testCase.wantModelID)
				}
				return
			}

			if err == nil {
				t.Fatalf("LoadSelectedModel() error = nil, want error containing %q", testCase.wantErrorSubstr)
			}
			if !strings.Contains(err.Error(), testCase.wantErrorSubstr) {
				t.Errorf("LoadSelectedModel() error = %q, want it to contain %q", err.Error(), testCase.wantErrorSubstr)
			}
		})
	}
}

// TestModelStoreSaveSelectedModel はディレクトリ作成・権限設定・上書き保存を確認します。
func TestModelStoreSaveSelectedModel(t *testing.T) {
	homeDirectory := t.TempDir()
	store := &ModelStore{
		userHomeDirectory: func() (string, error) {
			return homeDirectory, nil
		},
	}

	err := store.SaveSelectedModel("plamo-3.1-prime")
	if err != nil {
		t.Fatalf("SaveSelectedModel() error = %v", err)
	}

	configDirectoryPath := filepath.Join(homeDirectory, ".plamo")
	configFilePath := filepath.Join(configDirectoryPath, "config.toml")

	if runtime.GOOS != "windows" {
		directoryInfo, statErr := os.Stat(configDirectoryPath)
		if statErr != nil {
			t.Fatal(statErr)
		}
		if directoryInfo.Mode().Perm() != 0o700 {
			t.Errorf("directory mode = %#o, want 0700", directoryInfo.Mode().Perm())
		}

		fileInfo, statErr := os.Stat(configFilePath)
		if statErr != nil {
			t.Fatal(statErr)
		}
		if fileInfo.Mode().Perm() != 0o600 {
			t.Errorf("file mode = %#o, want 0600", fileInfo.Mode().Perm())
		}
	}

	loadedModelID, err := store.LoadSelectedModel()
	if err != nil {
		t.Fatalf("LoadSelectedModel() error = %v", err)
	}
	if loadedModelID != "plamo-3.1-prime" {
		t.Errorf("LoadSelectedModel() = %q, want %q", loadedModelID, "plamo-3.1-prime")
	}

	// 別モデルで上書き保存できることを確認します。
	err = store.SaveSelectedModel("plamo-2.1-prime")
	if err != nil {
		t.Fatalf("SaveSelectedModel() overwrite error = %v", err)
	}

	loadedModelID, err = store.LoadSelectedModel()
	if err != nil {
		t.Fatalf("LoadSelectedModel() after overwrite error = %v", err)
	}
	if loadedModelID != "plamo-2.1-prime" {
		t.Errorf("LoadSelectedModel() after overwrite = %q, want %q", loadedModelID, "plamo-2.1-prime")
	}

	entries, err := os.ReadDir(configDirectoryPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "config.toml" {
		t.Errorf("unexpected files in config directory: %v", entries)
	}
}

// TestModelStoreSaveSelectedModelRejectsEmpty は空のモデル ID の保存を拒否することを確認します。
func TestModelStoreSaveSelectedModelRejectsEmpty(t *testing.T) {
	homeDirectory := t.TempDir()
	store := &ModelStore{
		userHomeDirectory: func() (string, error) {
			return homeDirectory, nil
		},
	}

	err := store.SaveSelectedModel("   ")
	if err == nil {
		t.Fatal("SaveSelectedModel() error = nil, want error for empty model ID")
	}

	configDirectoryPath := filepath.Join(homeDirectory, ".plamo")
	_, statErr := os.Stat(configDirectoryPath)
	if !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("expected config directory not to be created, stat err = %v", statErr)
	}
}

// TestModelStoreHomeDirectoryError はホームディレクトリ取得失敗時にエラーを返すことを確認します。
func TestModelStoreHomeDirectoryError(t *testing.T) {
	homeLookupError := errors.New("home unavailable")
	store := &ModelStore{
		userHomeDirectory: func() (string, error) {
			return "", homeLookupError
		},
	}

	_, loadErr := store.LoadSelectedModel()
	if !errors.Is(loadErr, homeLookupError) {
		t.Errorf("LoadSelectedModel() error = %v, want %v", loadErr, homeLookupError)
	}

	saveErr := store.SaveSelectedModel("plamo-3.1-prime")
	if !errors.Is(saveErr, homeLookupError) {
		t.Errorf("SaveSelectedModel() error = %v, want %v", saveErr, homeLookupError)
	}
}

// writeTestConfigFile はテスト用の ~/.plamo/config.toml を作成します。
func writeTestConfigFile(t *testing.T, homeDirectory, contents string) {
	t.Helper()
	configDirectoryPath := filepath.Join(homeDirectory, ".plamo")
	err := os.MkdirAll(configDirectoryPath, 0o700)
	if err != nil {
		t.Fatal(err)
	}
	configFilePath := filepath.Join(configDirectoryPath, "config.toml")
	err = os.WriteFile(configFilePath, []byte(contents), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}
