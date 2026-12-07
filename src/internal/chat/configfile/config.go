package configfile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	toml "github.com/pelletier/go-toml/v2"
)

const (
	configFilename           = "config.toml"
	configDirectoryMode      = 0o700
	configFileMode           = 0o600
	tempConfigFilenamePrefix = "config.toml.tmp-*"
)

// configDocument は ~/.plamo/config.toml に保存する設定項目を表します。
type configDocument struct {
	Model string `toml:"model"`
}

// ModelStore は ~/.plamo/config.toml への選択モデルの読み書きを扱います。
type ModelStore struct {
	userHomeDirectory func() (string, error)
}

// NewModelStore はユーザーのホームディレクトリ配下の config.toml を使う ModelStore を作成します。
func NewModelStore() *ModelStore {
	return &ModelStore{
		userHomeDirectory: os.UserHomeDir,
	}
}

// LoadSelectedModel は ~/.plamo/config.toml から保存済みのモデル ID を読み込みます。
// 設定ディレクトリや設定ファイルが存在しない場合は空文字列と nil を返します。
func (store *ModelStore) LoadSelectedModel() (string, error) {
	homeDirectory, err := store.userHomeDirectory()
	if err != nil {
		return "", fmt.Errorf("ホームディレクトリを取得できませんでした（%w）", err)
	}

	configPath := filepath.Join(homeDirectory, configDirectoryName, configFilename)
	fileInfo, err := os.Stat(configPath)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("~/.plamo/config.toml を確認できませんでした（%w）", err)
	}
	if !fileInfo.Mode().IsRegular() {
		return "", errors.New("~/.plamo/config.toml は通常ファイルとして配置してください")
	}

	contents, err := os.ReadFile(configPath)
	if err != nil {
		return "", fmt.Errorf("~/.plamo/config.toml を読み込めませんでした（%w）", err)
	}

	var document configDocument
	err = toml.Unmarshal(contents, &document)
	if err != nil {
		return "", fmt.Errorf("~/.plamo/config.toml を解析できませんでした（%w）", err)
	}

	return strings.TrimSpace(document.Model), nil
}

// SaveSelectedModel は選択されたモデル ID を ~/.plamo/config.toml に保存します。
// ~/.plamo ディレクトリが存在しない場合は権限 0700 で作成し、設定ファイルは権限 0600 で保存します。
func (store *ModelStore) SaveSelectedModel(modelID string) error {
	trimmedModelID := strings.TrimSpace(modelID)
	if trimmedModelID == "" {
		return errors.New("保存するモデル ID を指定してください")
	}

	homeDirectory, err := store.userHomeDirectory()
	if err != nil {
		return fmt.Errorf("ホームディレクトリを取得できませんでした（%w）", err)
	}

	configDirectoryPath := filepath.Join(homeDirectory, configDirectoryName)
	err = os.MkdirAll(configDirectoryPath, configDirectoryMode)
	if err != nil {
		return fmt.Errorf("~/.plamo を作成できませんでした（%w）", err)
	}

	document := configDocument{
		Model: trimmedModelID,
	}
	encoded, err := toml.Marshal(document)
	if err != nil {
		return fmt.Errorf("~/.plamo/config.toml の内容を生成できませんでした（%w）", err)
	}

	configPath := filepath.Join(configDirectoryPath, configFilename)
	return writeConfigFileAtomically(configDirectoryPath, configPath, encoded)
}

// writeConfigFileAtomically は一時ファイルへ権限 0600 で書き込んだ後にリネームして設定ファイルを更新します。
func writeConfigFileAtomically(directoryPath, targetPath string, contents []byte) error {
	tempFile, err := os.CreateTemp(directoryPath, tempConfigFilenamePrefix)
	if err != nil {
		return fmt.Errorf("~/.plamo/config.toml の一時ファイルを作成できませんでした（%w）", err)
	}
	tempPath := tempFile.Name()
	keepTempFile := false
	defer func() {
		if !keepTempFile {
			_ = os.Remove(tempPath)
		}
	}()

	err = tempFile.Chmod(configFileMode)
	if err != nil {
		_ = tempFile.Close()
		return fmt.Errorf("~/.plamo/config.toml の権限を設定できませんでした（%w）", err)
	}

	_, err = tempFile.Write(contents)
	if err != nil {
		_ = tempFile.Close()
		return fmt.Errorf("~/.plamo/config.toml に書き込めませんでした（%w）", err)
	}

	err = tempFile.Close()
	if err != nil {
		return fmt.Errorf("~/.plamo/config.toml を閉じられませんでした（%w）", err)
	}

	err = os.Rename(tempPath, targetPath)
	if err != nil {
		return fmt.Errorf("~/.plamo/config.toml を保存できませんでした（%w）", err)
	}

	keepTempFile = true
	return nil
}
