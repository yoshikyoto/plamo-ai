// Package session は CLI から利用するチャットの操作を提供します。
package session

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/service"
)

// Session はチャットの操作をサービスに委譲し、選択したモデルと取得済みモデル一覧を保持します。
type Session struct {
	mu                sync.RWMutex
	service           *service.Service
	models            []service.Model
	selectedModelID   string
	initializeWarning error
}

// New は指定されたチャットサービスを使う Session を作成します。
func New(chatService *service.Service) *Session {
	return &Session{service: chatService}
}

// Initialize は起動時のモデル一覧を取得してキャッシュし、初期モデルを選択します。
// 保存済みモデルの設定読み込みに失敗した場合は警告を保持し、作成時刻が最新のモデルにフォールバックします。
// 戻り値のモデル一覧は取得元の順序で返します。
func (session *Session) Initialize(ctx context.Context) ([]service.Model, error) {
	return session.InitializeWithModel(ctx, "")
}

// InitializeWithModel は起動時のモデル一覧を取得してキャッシュし、初期モデルを選択します。
// modelID が指定された場合は設定ファイルの読み込みをスキップし、一覧から一致するモデルを選択します。
// 一致するモデルが存在しない場合はエラーを返します。
// modelID が空の場合は保存済みモデルまたは作成時刻が最新のモデルを選択します。
// 戻り値のモデル一覧は取得元の順序で返します。
func (session *Session) InitializeWithModel(ctx context.Context, modelID string) ([]service.Model, error) {
	models, err := session.service.ListModels(ctx)
	if err != nil {
		return nil, fmt.Errorf("モデル一覧を取得できませんでした（%w）", err)
	}

	var selected service.Model
	var warning error
	if modelID != "" {
		selected, err = service.SelectModelByID(models, modelID)
		if err != nil {
			return nil, fmt.Errorf("指定されたモデルを選択できませんでした（%w）", err)
		}
	} else {
		savedModelID, loadErr := session.service.LoadSavedModel()
		if loadErr != nil {
			warning = fmt.Errorf("設定ファイルを読み込めなかったため、最新のモデルを選択します（%w）", loadErr)
			savedModelID = ""
		}

		selected, err = service.SelectInitialModelWithSaved(models, savedModelID)
		if err != nil {
			return nil, fmt.Errorf("初期モデルを選択できませんでした（%w）", err)
		}
	}

	sortedModels := service.SortModelsForDisplay(models)

	session.mu.Lock()
	session.models = sortedModels
	session.selectedModelID = selected.ID
	session.initializeWarning = warning
	session.mu.Unlock()

	return models, nil
}

// InitializeWarning は起動時の設定ファイル読み込みで発生した警告を返します。問題がなければ nil です。
func (session *Session) InitializeWarning() error {
	session.mu.RLock()
	defer session.mu.RUnlock()
	return session.initializeWarning
}

// SelectedModelID は選択したモデルの ID を返します。初期化前は空文字列です。
func (session *Session) SelectedModelID() string {
	session.mu.RLock()
	defer session.mu.RUnlock()
	return session.selectedModelID
}

// AvailableModelIDs は起動時に取得したモデル ID の一覧を表示順で返します。
func (session *Session) AvailableModelIDs() []string {
	session.mu.RLock()
	defer session.mu.RUnlock()

	modelIDs := make([]string, 0, len(session.models))
	for _, candidate := range session.models {
		modelIDs = append(modelIDs, candidate.ID)
	}
	return modelIDs
}

// SelectModel はキャッシュされたモデル一覧からモデルを切り替え、設定ストアへ保存します。
// 設定の保存に失敗した場合でも、現在のセッション上の選択モデルは切り替えられます。
func (session *Session) SelectModel(modelID string) error {
	session.mu.Lock()
	found := false
	for _, candidate := range session.models {
		if candidate.ID == modelID {
			found = true
			break
		}
	}
	if !found {
		session.mu.Unlock()
		return fmt.Errorf("モデル %q は利用可能な一覧にありません", modelID)
	}
	session.selectedModelID = modelID
	session.mu.Unlock()

	err := session.service.SaveSelectedModel(modelID)
	if err != nil {
		return fmt.Errorf("選択したモデルを設定ファイルに保存できませんでした（%w）", err)
	}
	return nil
}

// SendMessage は選択中のモデルにその回のプロンプトを送り、応答テキストを返します。
func (session *Session) SendMessage(ctx context.Context, prompt string) (string, error) {
	modelID := session.SelectedModelID()
	if modelID == "" {
		return "", errors.New("チャットに使うモデルが選択されていません")
	}
	return session.service.SendMessage(ctx, modelID, prompt)
}
