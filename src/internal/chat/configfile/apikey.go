// Package configfile は PLaMo CLI の設定ファイルの読み書きを扱います。
package configfile

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	apiKeyEnvironmentVariable = "PLAMO_API_KEY"
	configDirectoryName       = ".plamo"
	apiKeyFilename            = "api_key.txt"
)

var errAPIKeyNotConfigured = errors.New("PLAMO_API_KEY を設定するか、~/.plamo/api_key.txt に API キーを 1 行で保存してください")

// LoadAPIKey は PLAMO_API_KEY を優先し、空の場合は ~/.plamo/api_key.txt からキーを読み込みます。
func LoadAPIKey() (string, error) {
	return loadAPIKey(os.Getenv(apiKeyEnvironmentVariable), os.UserHomeDir)
}

// loadAPIKey はファイルが必要になった時点でホームディレクトリを取得します。
func loadAPIKey(environmentKey string, userHomeDirectory func() (string, error)) (string, error) {
	if environmentKey != "" {
		return environmentKey, nil
	}

	homeDirectory, err := userHomeDirectory()
	if err != nil {
		return "", fmt.Errorf("ホームディレクトリを取得できませんでした。PLAMO_API_KEY を設定してください（%w）", err)
	}
	configDirectory, err := os.OpenRoot(filepath.Join(homeDirectory, configDirectoryName))
	if errors.Is(err, fs.ErrNotExist) {
		return "", errAPIKeyNotConfigured
	}
	if err != nil {
		return "", fmt.Errorf("~/.plamo を開けませんでした（%w）", err)
	}
	defer func() {
		_ = configDirectory.Close()
	}()

	directoryInfo, err := configDirectory.Stat(".")
	if err != nil {
		return "", fmt.Errorf("~/.plamo の権限を確認できませんでした（%w）", err)
	}
	if directoryInfo.Mode().Perm()&0o077 != 0 {
		return "", errors.New("~/.plamo の権限を 0700 に変更してください")
	}

	apiKey, err := readAPIKeyFile(configDirectory)
	if errors.Is(err, fs.ErrNotExist) {
		return "", errAPIKeyNotConfigured
	}
	return apiKey, err
}

// readAPIKeyFile は設定ディレクトリ内の通常ファイルを開き、権限を確認してキーを読み込みます。
func readAPIKeyFile(configDirectory *os.Root) (string, error) {
	fileInfo, err := configDirectory.Stat(apiKeyFilename)
	if err != nil {
		return "", fmt.Errorf("~/.plamo/api_key.txt を確認できませんでした（%w）", err)
	}
	if err := validateAPIKeyFileMode(fileInfo.Mode()); err != nil {
		return "", err
	}

	file, err := configDirectory.Open(apiKeyFilename)
	if err != nil {
		return "", fmt.Errorf("~/.plamo/api_key.txt を開けませんでした（%w）", err)
	}
	defer func() {
		_ = file.Close()
	}()

	openedFileInfo, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("~/.plamo/api_key.txt の権限を確認できませんでした（%w）", err)
	}
	if err := validateAPIKeyFileMode(openedFileInfo.Mode()); err != nil {
		return "", err
	}

	contents, err := io.ReadAll(file)
	if err != nil {
		return "", fmt.Errorf("~/.plamo/api_key.txt を読み込めませんでした（%w）", err)
	}
	apiKey := strings.TrimRight(string(contents), "\r\n")
	if apiKey == "" {
		return "", errAPIKeyNotConfigured
	}
	if strings.ContainsAny(apiKey, "\r\n") {
		return "", errors.New("~/.plamo/api_key.txt に API キーを 1 行で保存してください")
	}
	return apiKey, nil
}

// validateAPIKeyFileMode は通常ファイルで、所有者のみにアクセス権があることを確認します。
func validateAPIKeyFileMode(mode fs.FileMode) error {
	if !mode.IsRegular() {
		return errors.New("~/.plamo/api_key.txt に API キーを通常ファイルとして保存してください")
	}
	if mode.Perm()&0o077 != 0 {
		return errors.New("~/.plamo/api_key.txt の権限を 0600 に変更してください")
	}
	return nil
}
