// Package cli は PLaMo CLI の端末入出力を扱います。
package cli

import (
	"context"
	"io"
	"os"
	"time"

	"github.com/charmbracelet/x/term"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/session"
)

// Run は初期モデルを選択し、単発実行または対話モードを開始します。
func Run(ctx context.Context, input io.Reader, output io.Writer, reportError func(error), chatSession *session.Session, options Options) error {
	startupContext, cancelStartup := context.WithTimeout(ctx, 10*time.Second)
	_, err := chatSession.InitializeWithModel(startupContext, options.ModelID)
	cancelStartup()
	if err != nil {
		return err
	}
	warning := chatSession.InitializeWarning()
	if warning != nil && reportError != nil {
		reportError(warning)
	}
	if options.Prompt != "" {
		return runSinglePrompt(ctx, output, chatSession, options.Prompt)
	}

	if isTerminal(input) && isTerminal(output) {
		return runChatScreen(ctx, input, output, reportError, chatSession)
	}
	return runLineChat(ctx, input, output, reportError, chatSession)
}

// isTerminal は入出力先のファイルが端末に接続されているかを返します。
func isTerminal(stream any) bool {
	file, ok := stream.(*os.File)
	return ok && term.IsTerminal(file.Fd())
}
