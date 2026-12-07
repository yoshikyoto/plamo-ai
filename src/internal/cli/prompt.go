package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/session"
)

// Options はコマンドライン引数から解析した実行オプションを表します。
type Options struct {
	ModelID string
	Prompt  string
}

// ParseOptions はコマンドライン引数からオプションと単発実行のプロンプトを解析します。
// オプションはプロンプトの前のみ受け付け、--model / -m は単発実行時のみ指定できます。
func ParseOptions(arguments []string) (Options, error) {
	flagSet := flag.NewFlagSet("plamo", flag.ContinueOnError)
	flagSet.SetOutput(io.Discard)

	var modelID string
	flagSet.StringVar(&modelID, "model", "", "使用するモデル ID")
	flagSet.StringVar(&modelID, "m", "", "使用するモデル ID")

	err := flagSet.Parse(arguments)
	if err != nil {
		return Options{}, fmt.Errorf("引数の指定が正しくありません（%w）", err)
	}

	modelSpecified := false
	flagSet.Visit(func(visited *flag.Flag) {
		if visited.Name == "model" || visited.Name == "m" {
			modelSpecified = true
		}
	})

	if modelSpecified && strings.TrimSpace(modelID) == "" {
		return Options{}, errors.New("--model にはモデル ID を指定してください")
	}

	remaining := flagSet.Args()
	switch len(remaining) {
	case 0:
		if modelSpecified {
			return Options{}, errors.New("--model オプションは単発実行でプロンプトを指定した場合のみ利用できます")
		}
		return Options{}, nil
	case 1:
		if strings.TrimSpace(remaining[0]) == "" {
			return Options{}, errors.New("プロンプトを入力してください")
		}
		return Options{
			ModelID: modelID,
			Prompt:  remaining[0],
		}, nil
	default:
		return Options{}, errors.New(`プロンプトを 1 個の引数として渡してください（例 plamo "こんにちは 世界"）`)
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
