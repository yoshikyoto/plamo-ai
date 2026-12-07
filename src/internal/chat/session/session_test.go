package session

import (
	"context"
	"testing"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/service"
)

// modelList はテスト用のモデル一覧を提供します。
type modelList []service.Model

// ListModels はテスト用のモデル一覧をそのまま返します。
func (models modelList) ListModels(context.Context) ([]service.Model, error) {
	return models, nil
}

// TestInitializeSelectedModel は起動時の選択結果をセッションから取得できることを確認します。
func TestInitializeSelectedModel(t *testing.T) {
	oldest, zero, recent, latest := int64(-1), int64(0), int64(1), int64(2)
	tests := []struct {
		name   string
		models modelList
		wantID string
	}{
		{
			name: "chooses the latest timestamp from an unsorted list",
			models: modelList{
				{ID: "model-a", Created: &recent},
				{ID: "model-z", Created: &latest},
				{ID: "model-b", Created: &oldest},
			},
			wantID: "model-z",
		},
		{
			name: "breaks a timestamp tie by model ID",
			models: modelList{
				{ID: "model-z", Created: &latest},
				{ID: "model-a", Created: &latest},
			},
			wantID: "model-a",
		},
		{
			name: "skips missing timestamps and treats zero as a timestamp",
			models: modelList{
				{ID: "missing"},
				{ID: "model-a", Created: &oldest},
				{ID: "model-z", Created: &zero},
			},
			wantID: "model-z",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			chatSession := New(service.New(test.models))
			if _, err := chatSession.Initialize(t.Context()); err != nil {
				t.Fatalf("Initialize() error = %v", err)
			}
			if got := chatSession.SelectedModelID(); got != test.wantID {
				t.Errorf("SelectedModelID() = %q, want %q", got, test.wantID)
			}
		})
	}
}
