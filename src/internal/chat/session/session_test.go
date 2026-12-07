package session

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/service"
)

// chatAPIStub はモデル一覧とチャット送信の結果をテストから指定できる API です。
type chatAPIStub struct {
	models         []service.Model
	listCallsCount *int
	sendMessage    func(ctx context.Context, modelID, prompt string) (string, error)
}

// ListModels はテスト用のモデル一覧をそのまま返し、呼び出し回数を記録します。
func (api chatAPIStub) ListModels(context.Context) ([]service.Model, error) {
	if api.listCallsCount != nil {
		*api.listCallsCount++
	}
	return api.models, nil
}

// SendMessage はテストに指定された送信処理を呼び出します。
func (api chatAPIStub) SendMessage(ctx context.Context, modelID, prompt string) (string, error) {
	return api.sendMessage(ctx, modelID, prompt)
}

// modelStoreStub はモデル設定の読み書きをテストから制御できる ModelStore です。
type modelStoreStub struct {
	loadedModelID string
	loadError     error
	loadCalls     int
	savedModelIDs []string
	saveError     error
}

// LoadSelectedModel はテストで設定したモデル ID とエラーを返し、呼び出し回数を記録します。
func (store *modelStoreStub) LoadSelectedModel() (string, error) {
	store.loadCalls++
	return store.loadedModelID, store.loadError
}

// SaveSelectedModel は保存要求されたモデル ID を記録し、テストで設定したエラーを返します。
func (store *modelStoreStub) SaveSelectedModel(modelID string) error {
	store.savedModelIDs = append(store.savedModelIDs, modelID)
	return store.saveError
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
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			chatSession := New(service.New(chatAPIStub{models: testCase.models}))
			_, err := chatSession.Initialize(t.Context())
			if err != nil {
				t.Fatalf("Initialize() error = %v", err)
			}
			got := chatSession.SelectedModelID()
			if got != testCase.wantID {
				t.Errorf("SelectedModelID() = %q, want %q", got, testCase.wantID)
			}
		})
	}
}

// TestInitializeWithModelStore は保存済みモデル復元・フォールバック・読み込み失敗時の警告を確認します。
func TestInitializeWithModelStore(t *testing.T) {
	older, latest := int64(100), int64(200)
	models := []service.Model{
		{ID: "plamo-beta"},
		{ID: "plamo-2.1-prime", Created: &older},
		{ID: "plamo-3.1-prime", Created: &latest},
	}

	tests := []struct {
		name          string
		loadedModelID string
		loadError     error
		wantSelected  string
		wantWarning   string
	}{
		{
			name:          "restores saved model when present",
			loadedModelID: "plamo-2.1-prime",
			wantSelected:  "plamo-2.1-prime",
		},
		{
			name:          "falls back to latest when saved model is absent",
			loadedModelID: "plamo-retired",
			wantSelected:  "plamo-3.1-prime",
		},
		{
			name:         "records warning and falls back when config load fails",
			loadError:    errors.New("invalid toml"),
			wantSelected: "plamo-3.1-prime",
			wantWarning:  "invalid toml",
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			store := &modelStoreStub{
				loadedModelID: testCase.loadedModelID,
				loadError:     testCase.loadError,
			}
			chatService := service.NewWithModelStore(chatAPIStub{models: models}, store)
			chatSession := New(chatService)

			_, err := chatSession.Initialize(t.Context())
			if err != nil {
				t.Fatalf("Initialize() error = %v", err)
			}
			if chatSession.SelectedModelID() != testCase.wantSelected {
				t.Errorf("SelectedModelID() = %q, want %q", chatSession.SelectedModelID(), testCase.wantSelected)
			}
			if len(store.savedModelIDs) != 0 {
				t.Errorf("Initialize() should not save model, saved = %v", store.savedModelIDs)
			}

			warning := chatSession.InitializeWarning()
			if testCase.wantWarning == "" {
				if warning != nil {
					t.Errorf("InitializeWarning() = %v, want nil", warning)
				}
				return
			}
			if warning == nil || !strings.Contains(warning.Error(), testCase.wantWarning) {
				t.Errorf("InitializeWarning() = %v, want it to contain %q", warning, testCase.wantWarning)
			}
		})
	}
}

// TestInitializeWithModel はモデル ID 指定時の初期化動作と設定ファイル非参照を確認します。
func TestInitializeWithModel(t *testing.T) {
	older, latest := int64(100), int64(200)
	models := []service.Model{
		{ID: "plamo-beta"},
		{ID: "plamo-2.1-prime", Created: &older},
		{ID: "plamo-3.1-prime", Created: &latest},
	}

	t.Run("selects specified model without reading or writing config", func(t *testing.T) {
		var sentModelID string
		api := chatAPIStub{
			models: models,
			sendMessage: func(_ context.Context, modelID, _ string) (string, error) {
				sentModelID = modelID
				return "ok", nil
			},
		}
		store := &modelStoreStub{
			loadedModelID: "plamo-3.1-prime",
			loadError:     errors.New("broken toml"),
		}
		chatSession := New(service.NewWithModelStore(api, store))

		_, err := chatSession.InitializeWithModel(t.Context(), "plamo-2.1-prime")
		if err != nil {
			t.Fatalf("InitializeWithModel() error = %v, want nil", err)
		}
		if chatSession.SelectedModelID() != "plamo-2.1-prime" {
			t.Errorf("SelectedModelID() = %q, want plamo-2.1-prime", chatSession.SelectedModelID())
		}
		if store.loadCalls != 0 {
			t.Errorf("LoadSelectedModel() call count = %d, want 0", store.loadCalls)
		}
		if len(store.savedModelIDs) != 0 {
			t.Errorf("SaveSelectedModel() calls = %v, want none", store.savedModelIDs)
		}
		if chatSession.InitializeWarning() != nil {
			t.Errorf("InitializeWarning() = %v, want nil", chatSession.InitializeWarning())
		}

		_, err = chatSession.SendMessage(t.Context(), "こんにちは")
		if err != nil {
			t.Fatalf("SendMessage() error = %v, want nil", err)
		}
		if sentModelID != "plamo-2.1-prime" {
			t.Errorf("sent model ID = %q, want plamo-2.1-prime", sentModelID)
		}
	})

	t.Run("returns error when specified model does not exist", func(t *testing.T) {
		store := &modelStoreStub{
			loadedModelID: "plamo-3.1-prime",
		}
		chatSession := New(service.NewWithModelStore(chatAPIStub{models: models}, store))

		_, err := chatSession.InitializeWithModel(t.Context(), "plamo-unknown")
		if err == nil {
			t.Fatal("InitializeWithModel() error = nil, want error")
		}
		if !strings.Contains(err.Error(), "plamo-unknown") {
			t.Errorf("InitializeWithModel() error = %q, want it to contain plamo-unknown", err.Error())
		}
		if store.loadCalls != 0 {
			t.Errorf("LoadSelectedModel() call count = %d, want 0", store.loadCalls)
		}
		if len(store.savedModelIDs) != 0 {
			t.Errorf("SaveSelectedModel() calls = %v, want none", store.savedModelIDs)
		}
		if chatSession.SelectedModelID() != "" {
			t.Errorf("SelectedModelID() = %q, want empty", chatSession.SelectedModelID())
		}
	})

	t.Run("falls back to saved model flow when model ID is empty", func(t *testing.T) {
		store := &modelStoreStub{
			loadedModelID: "plamo-2.1-prime",
		}
		chatSession := New(service.NewWithModelStore(chatAPIStub{models: models}, store))

		_, err := chatSession.InitializeWithModel(t.Context(), "")
		if err != nil {
			t.Fatalf("InitializeWithModel() error = %v, want nil", err)
		}
		if chatSession.SelectedModelID() != "plamo-2.1-prime" {
			t.Errorf("SelectedModelID() = %q, want plamo-2.1-prime", chatSession.SelectedModelID())
		}
		if store.loadCalls != 1 {
			t.Errorf("LoadSelectedModel() call count = %d, want 1", store.loadCalls)
		}
	})
}

// TestAvailableModelIDsAndSelectModel はキャッシュされた一覧の並び順・切り替え・保存を確認します。
func TestAvailableModelIDsAndSelectModel(t *testing.T) {
	older, latest := int64(100), int64(200)
	listCalls := 0
	var sentModelIDs []string
	api := chatAPIStub{
		models: []service.Model{
			{ID: "plamo-beta"},
			{ID: "plamo-2.1-prime", Created: &older},
			{ID: "plamo-3.1-prime", Created: &latest},
		},
		listCallsCount: &listCalls,
		sendMessage: func(_ context.Context, modelID, _ string) (string, error) {
			sentModelIDs = append(sentModelIDs, modelID)
			return "ok", nil
		},
	}
	store := &modelStoreStub{}
	chatSession := New(service.NewWithModelStore(api, store))

	_, err := chatSession.Initialize(t.Context())
	if err != nil {
		t.Fatalf("Initialize() error = %v", err)
	}

	wantOrder := []string{"plamo-3.1-prime", "plamo-2.1-prime", "plamo-beta"}
	gotOrder := chatSession.AvailableModelIDs()
	if !slices.Equal(gotOrder, wantOrder) {
		t.Errorf("AvailableModelIDs() = %v, want %v", gotOrder, wantOrder)
	}

	err = chatSession.SelectModel("plamo-2.1-prime")
	if err != nil {
		t.Fatalf("SelectModel() error = %v", err)
	}
	if chatSession.SelectedModelID() != "plamo-2.1-prime" {
		t.Errorf("SelectedModelID() = %q, want plamo-2.1-prime", chatSession.SelectedModelID())
	}
	if !slices.Equal(store.savedModelIDs, []string{"plamo-2.1-prime"}) {
		t.Errorf("savedModelIDs = %v, want [plamo-2.1-prime]", store.savedModelIDs)
	}

	_, err = chatSession.SendMessage(t.Context(), "こんにちは")
	if err != nil {
		t.Fatalf("SendMessage() error = %v", err)
	}
	if !slices.Equal(sentModelIDs, []string{"plamo-2.1-prime"}) {
		t.Errorf("sentModelIDs = %v, want [plamo-2.1-prime]", sentModelIDs)
	}
	if listCalls != 1 {
		t.Errorf("ListModels call count = %d, want 1", listCalls)
	}
}

// TestSelectModelErrors は未知モデルの拒否と保存失敗時の挙動を確認します。
func TestSelectModelErrors(t *testing.T) {
	older, latest := int64(100), int64(200)
	models := []service.Model{
		{ID: "plamo-2.1-prime", Created: &older},
		{ID: "plamo-3.1-prime", Created: &latest},
	}
	saveFailure := errors.New("disk full")
	store := &modelStoreStub{saveError: saveFailure}
	chatSession := New(service.NewWithModelStore(chatAPIStub{models: models}, store))

	_, err := chatSession.Initialize(t.Context())
	if err != nil {
		t.Fatalf("Initialize() error = %v", err)
	}

	err = chatSession.SelectModel("plamo-unknown")
	if err == nil {
		t.Fatal("SelectModel() with unknown model succeeded, want error")
	}
	if chatSession.SelectedModelID() != "plamo-3.1-prime" {
		t.Errorf("SelectedModelID() changed to %q on unknown model", chatSession.SelectedModelID())
	}
	if len(store.savedModelIDs) != 0 {
		t.Errorf("unknown model should not be saved, saved = %v", store.savedModelIDs)
	}

	err = chatSession.SelectModel("plamo-2.1-prime")
	if !errors.Is(err, saveFailure) {
		t.Fatalf("SelectModel() error = %v, want %v", err, saveFailure)
	}
	if chatSession.SelectedModelID() != "plamo-2.1-prime" {
		t.Errorf("SelectedModelID() = %q, want plamo-2.1-prime even when save fails", chatSession.SelectedModelID())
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
	_, err := chatSession.Initialize(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	_, err = chatSession.SendMessage(t.Context(), prompts[0])
	if err != apiError {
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
	_, err := chatSession.SendMessage(t.Context(), "プロンプト")
	if err == nil {
		t.Fatal("SendMessage succeeded without selecting a model")
	}
}
