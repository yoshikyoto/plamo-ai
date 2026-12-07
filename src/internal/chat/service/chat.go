package service

import "context"

// SendMessage は指定したモデルにプロンプトを送り、応答が完了するまで待ちます。
func (service *Service) SendMessage(ctx context.Context, modelID, prompt string) (string, error) {
	return service.api.SendMessage(ctx, modelID, prompt)
}
