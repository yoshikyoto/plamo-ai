package session

import (
	"context"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/service"
)

type Session struct {
	service *service.Service
}

func New(chatService *service.Service) *Session {
	return &Session{service: chatService}
}

func (session *Session) ListModels(ctx context.Context) ([]service.Model, error) {
	return session.service.ListModels(ctx)
}
