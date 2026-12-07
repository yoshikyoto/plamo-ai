// Package session は CLI から利用するチャットの操作を提供します。
package session

import (
	"context"
	"errors"
	"fmt"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/service"
)

// Session はチャットの操作をサービスに委譲し、選択したモデルを保持します。
type Session struct {
	service         *service.Service
	selectedModelID string
}

// New は指定されたチャットサービスを使う Session を作成します。
func New(chatService *service.Service) *Session {
	return &Session{service: chatService}
}

// Initialize は起動時のモデルを選択し、一覧を取得元の順序で返します。
func (session *Session) Initialize(ctx context.Context) ([]service.Model, error) {
	models, err := session.service.ListModels(ctx)
	if err != nil {
		return nil, fmt.Errorf("モデル一覧を取得できませんでした（%w）", err)
	}
	selected, err := service.SelectInitialModel(models)
	if err != nil {
		return nil, fmt.Errorf("初期モデルを選択できませんでした（%w）", err)
	}
	session.selectedModelID = selected.ID
	return models, nil
}

// SelectedModelID は選択したモデルの ID を返します。初期化前は空文字列です。
func (session *Session) SelectedModelID() string {
	return session.selectedModelID
}

// SendMessage は選択中のモデルにその回のプロンプトを送り、応答テキストを返します。
func (session *Session) SendMessage(ctx context.Context, prompt string) (string, error) {
	modelID := session.SelectedModelID()
	if modelID == "" {
		return "", errors.New("チャットに使うモデルが選択されていません")
	}
	return session.service.SendMessage(ctx, modelID, prompt)
}
