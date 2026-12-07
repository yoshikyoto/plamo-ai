// Package session は CLI から利用するチャットの操作を提供します。
package session

import (
	"context"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/service"
)

// Session はチャットの操作をサービスに委譲します。
type Session struct {
	service *service.Service
}

// New は指定されたチャットサービスを使う Session を作成します。
func New(chatService *service.Service) *Session {
	return &Session{service: chatService}
}

// ListModels は利用可能なモデルを取得元の順序で返します。
func (session *Session) ListModels(ctx context.Context) ([]service.Model, error) {
	return session.service.ListModels(ctx)
}
