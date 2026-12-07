package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/session"
)

// runLineChat は標準入力を 1 行ずつ読み、応答を標準出力に書きます。
func runLineChat(ctx context.Context, input io.Reader, output io.Writer, reportError func(error), chatSession *session.Session) error {
	if _, err := fmt.Fprintln(output, "モデル "+chatSession.SelectedModelID()); err != nil {
		return fmt.Errorf("モデル ID を出力できませんでした（%w）", err)
	}

	reader := bufio.NewReader(input)
	for {
		line, readErr := reader.ReadString('\n')
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return fmt.Errorf("標準入力を読み込めませんでした（%w）", readErr)
		}
		if lineWithoutNewline, found := strings.CutSuffix(line, "\n"); found {
			line = strings.TrimSuffix(lineWithoutNewline, "\r")
		}
		command := strings.TrimSpace(line)
		if isExitCommand(command) {
			return nil
		}
		if isModelCommand(command) {
			if reportError != nil {
				reportError(errors.New("/model コマンドは端末の対話画面でのみ利用できます"))
			}
		} else if command != "" {
			response, err := chatSession.SendMessage(ctx, line)
			if err != nil {
				reportError(err)
			} else if err := writeResponse(output, response); err != nil {
				return err
			}
		}
		if readErr != nil {
			return nil
		}
	}
}
