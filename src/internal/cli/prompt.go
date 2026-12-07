package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/session"
)

// ParsePrompt は単発実行のプロンプトを取り出します。引数がない場合は空文字列を返します。
func ParsePrompt(arguments []string) (string, error) {
	switch len(arguments) {
	case 0:
		return "", nil
	case 1:
		if strings.TrimSpace(arguments[0]) == "" {
			return "", errors.New("プロンプトを入力してください")
		}
		return arguments[0], nil
	default:
		return "", errors.New(`プロンプトを 1 個の引数として渡してください（例 plamo "こんにちは 世界"）`)
	}
}

// runSinglePrompt はプロンプトを 1 回送信し、応答テキストを出力します。
func runSinglePrompt(ctx context.Context, output io.Writer, chatSession *session.Session, prompt string) error {
	response, err := chatSession.SendMessage(ctx, prompt)
	if err != nil {
		return err
	}
	return writeResponse(output, response)
}

// writeResponse は応答テキストを出力し、末尾に改行がない場合は補います。
func writeResponse(output io.Writer, response string) error {
	if !strings.HasSuffix(response, "\n") {
		response += "\n"
	}
	if _, err := io.WriteString(output, response); err != nil {
		return fmt.Errorf("チャットの応答を出力できませんでした（%w）", err)
	}
	return nil
}

// isExitCommand は対話モードの終了コマンドを判定します。
func isExitCommand(prompt string) bool {
	return prompt == "/exit" || prompt == "/quit"
}

// isModelCommand はモデル選択 UI を開くコマンドを判定します。
func isModelCommand(prompt string) bool {
	return prompt == "/model"
}
