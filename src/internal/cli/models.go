// Package cli は PLaMo CLI の端末入出力を扱います。
package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/session"
)

// Run はモデルの ID を取得元の順序で 1 行ずつ出力します。
func Run(ctx context.Context, output io.Writer, chatSession *session.Session) error {
	models, err := chatSession.ListModels(ctx)
	if err != nil {
		return fmt.Errorf("モデル一覧を取得できませんでした（%w）", err)
	}

	for _, model := range models {
		if _, err := fmt.Fprintln(output, model.ID); err != nil {
			return fmt.Errorf("モデル ID を出力できませんでした（%w）", err)
		}
	}
	return nil
}
