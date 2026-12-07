// Package cli は PLaMo CLI の端末入出力を扱います。
package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/session"
)

// Run は初期モデルを選択した後、モデル一覧の ID を取得元の順序で 1 行ずつ出力します。
func Run(ctx context.Context, output io.Writer, chatSession *session.Session) error {
	models, err := chatSession.Initialize(ctx)
	if err != nil {
		return err
	}

	for _, model := range models {
		if _, err := fmt.Fprintln(output, model.ID); err != nil {
			return fmt.Errorf("モデル ID を出力できませんでした（%w）", err)
		}
	}
	return nil
}
