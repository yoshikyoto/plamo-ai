package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/session"
)

func Run(ctx context.Context, output io.Writer, chatSession *session.Session) error {
	models, err := chatSession.ListModels(ctx)
	if err != nil {
		return fmt.Errorf("モデル一覧を取得できませんでした (%w)", err)
	}

	for _, model := range models {
		if _, err := fmt.Fprintln(output, model.ID); err != nil {
			return fmt.Errorf("モデル ID を出力できませんでした (%w)", err)
		}
	}
	return nil
}
