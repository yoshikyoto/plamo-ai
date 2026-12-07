// Package cli は PLaMo CLI の端末入出力を扱います。
package cli

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/session"
)

// Run は初期モデルを選択し、プロンプトがあれば応答を、引数なしの場合はモデル一覧を出力します。
func Run(ctx context.Context, output io.Writer, chatSession *session.Session, prompt string) error {
	startupContext, cancelStartup := context.WithTimeout(ctx, 10*time.Second)
	models, err := chatSession.Initialize(startupContext)
	cancelStartup()
	if err != nil {
		return err
	}
	if prompt != "" {
		return runSinglePrompt(ctx, output, chatSession, prompt)
	}

	for _, model := range models {
		if _, err := fmt.Fprintln(output, model.ID); err != nil {
			return fmt.Errorf("モデル ID を出力できませんでした（%w）", err)
		}
	}
	return nil
}
