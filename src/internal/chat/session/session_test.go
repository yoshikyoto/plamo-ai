package session

import (
	"context"
	"errors"
	"testing"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/service"
)

// chatAPIStub はモデル一覧とチャット送信の結果をテストから指定できる API です。
type chatAPIStub struct {
	models      []service.Model
	sendMessage func(ctx context.Context, modelID, prompt string) (string, error)
}

// ListModels はテスト用のモデル一覧をそのまま返します。
func (api chatAPIStub) ListModels(context.Context) ([]service.Model, error) {
	return api.models, nil
}

// SendMessage はテストに指定された送信処理を呼び出します。
func (api chatAPIStub) SendMessage(ctx context.Context, modelID, prompt string) (string, error) {
	return api.sendMessage(ctx, modelID, prompt)
}

// TestInitializeSelectedModel は起動時の選択結果をセッションから取得できることを確認します。
func TestInitializeSelectedModel(t *testing.T) {
	oldest, zero, recent, latest := int64(-1), int64(0), int64(1), int64(2)
	tests := []struct {
		name   string
		models []service.Model
		wantID string
	}{
		{
			name: "chooses the latest timestamp from an unsorted list",
			models: []service.Model{
				{ID: "model-a", Created: &recent},
				{ID: "model-z", Created: &latest},
				{ID: "model-b", Created: &oldest},
			},
			wantID: "model-z",
		},
		{
			name: "breaks a timestamp tie by model ID",
			models: []service.Model{
				{ID: "model-z", Created: &latest},
				{ID: "model-a", Created: &latest},
			},
			wantID: "model-a",
		},
		{
			name: "skips missing timestamps and treats zero as a timestamp",
			models: []service.Model{
				{ID: "missing"},
				{ID: "model-a", Created: &oldest},
				{ID: "model-z", Created: &zero},
			},
			wantID: "model-z",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			chatSession := New(service.New(chatAPIStub{models: test.models}))
			if _, err := chatSession.Initialize(t.Context()); err != nil {
				t.Fatalf("Initialize() error = %v", err)
			}
			if got := chatSession.SelectedModelID(); got != test.wantID {
				t.Errorf("SelectedModelID() = %q, want %q", got, test.wantID)
			}
		})
	}
}

// TestSendMessage は選択中のモデルに今回の入力だけを送り、エラーの後も送信できることを確認します。
func TestSendMessage(t *testing.T) {
	apiError := errors.New(`{"error":"overloaded"}`)
	prompts := []string{"最初の入力", "次の入力"}
	callsToAPI := 0
	api := chatAPIStub{
		models: []service.Model{
			{ID: "older", Created: new(int64(1))},
			{ID: "latest", Created: new(int64(2))},
		},
		sendMessage: func(_ context.Context, modelID, prompt string) (string, error) {
			if callsToAPI >= len(prompts) {
				t.Fatal("sent an unexpected chat request")
			}
			if modelID != "latest" || prompt != prompts[callsToAPI] {
				t.Errorf("sent model %q and prompt %q, want latest and %q", modelID, prompt, prompts[callsToAPI])
			}
			callsToAPI++
			if callsToAPI == 1 {
				return "", apiError
			}
			return "次の応答", nil
		},
	}
	chatSession := New(service.New(api))
	if _, err := chatSession.Initialize(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := chatSession.SendMessage(t.Context(), prompts[0]); err != apiError {
		t.Fatalf("first SendMessage error = %v, want the API error", err)
	}
	response, err := chatSession.SendMessage(t.Context(), prompts[1])
	if err != nil || response != "次の応答" {
		t.Errorf("second SendMessage returned %q, %v, want 次の応答", response, err)
	}
	if callsToAPI != len(prompts) {
		t.Errorf("chat requests = %d, want %d", callsToAPI, len(prompts))
	}
}

// TestSendMessageRequiresModel はモデル選択前の送信が API に到達しないことを確認します。
func TestSendMessageRequiresModel(t *testing.T) {
	api := chatAPIStub{sendMessage: func(context.Context, string, string) (string, error) {
		t.Fatal("called the API without selecting a model")
		return "", nil
	}}
	chatSession := New(service.New(api))
	if _, err := chatSession.SendMessage(t.Context(), "プロンプト"); err == nil {
		t.Fatal("SendMessage succeeded without selecting a model")
	}
}
