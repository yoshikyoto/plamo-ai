package service

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

// stubAPI は Service のテストで使う API のスタブです。
type stubAPI struct{}

// ListModels は空のモデル一覧を返します。
func (stub *stubAPI) ListModels(context.Context) ([]Model, error) {
	return nil, nil
}

// SendMessage は空の応答を返します。
func (stub *stubAPI) SendMessage(context.Context, string, string) (string, error) {
	return "", nil
}

// stubModelStore は Service のテストで使う ModelStore のスタブです。
type stubModelStore struct {
	loadedModelID string
	loadError     error
	savedModelID  string
	saveError     error
}

// LoadSelectedModel は設定されたモデル ID とエラーを返します。
func (stub *stubModelStore) LoadSelectedModel() (string, error) {
	return stub.loadedModelID, stub.loadError
}

// SaveSelectedModel は渡されたモデル ID を記録し、設定されたエラーを返します。
func (stub *stubModelStore) SaveSelectedModel(modelID string) error {
	stub.savedModelID = modelID
	return stub.saveError
}

// int64Pointer はテスト用の int64 ポインタを返します。
func int64Pointer(value int64) *int64 {
	return &value
}

// TestSelectInitialModelWithSaved は保存済みモデル優先の初期選択とフォールバックを確認します。
func TestSelectInitialModelWithSaved(t *testing.T) {
	models := []Model{
		{ID: "plamo-2.0-prime", Created: int64Pointer(100)},
		{ID: "plamo-3.1-prime", Created: int64Pointer(300)},
		{ID: "plamo-beta", Created: nil},
	}

	tests := []struct {
		name         string
		models       []Model
		savedModelID string
		wantModelID  string
		wantError    bool
	}{
		{
			name:         "prefers saved model over latest created",
			models:       models,
			savedModelID: "plamo-2.0-prime",
			wantModelID:  "plamo-2.0-prime",
		},
		{
			name:         "selects saved model even when created is nil",
			models:       models,
			savedModelID: "plamo-beta",
			wantModelID:  "plamo-beta",
		},
		{
			name:         "falls back to latest created when saved model is empty",
			models:       models,
			savedModelID: "",
			wantModelID:  "plamo-3.1-prime",
		},
		{
			name:         "falls back to latest created when saved model does not exist",
			models:       models,
			savedModelID: "plamo-unknown",
			wantModelID:  "plamo-3.1-prime",
		},
		{
			name:         "returns error when model list is empty",
			models:       nil,
			savedModelID: "plamo-3.1-prime",
			wantError:    true,
		},
		{
			name: "returns error when saved model is missing and all created are nil",
			models: []Model{
				{ID: "plamo-alpha", Created: nil},
				{ID: "plamo-beta", Created: nil},
			},
			savedModelID: "plamo-unknown",
			wantError:    true,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			selected, err := SelectInitialModelWithSaved(testCase.models, testCase.savedModelID)
			if testCase.wantError {
				if err == nil {
					t.Fatalf("SelectInitialModelWithSaved() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("SelectInitialModelWithSaved() error = %v, want nil", err)
			}
			if selected.ID != testCase.wantModelID {
				t.Errorf("SelectInitialModelWithSaved().ID = %q, want %q", selected.ID, testCase.wantModelID)
			}
		})
	}
}

// TestSelectModelByID は指定されたモデル ID による検索と検証エラーを確認します。
func TestSelectModelByID(t *testing.T) {
	models := []Model{
		{ID: "plamo-2.0-prime", Created: int64Pointer(100)},
		{ID: "plamo-3.1-prime", Created: int64Pointer(300)},
		{ID: "plamo-beta", Created: nil},
	}

	tests := []struct {
		name           string
		models         []Model
		modelID        string
		wantModelID    string
		wantError      bool
		wantErrContain string
	}{
		{
			name:        "selects matching model by ID",
			models:      models,
			modelID:     "plamo-2.0-prime",
			wantModelID: "plamo-2.0-prime",
		},
		{
			name:        "selects matching model even when created is nil",
			models:      models,
			modelID:     "plamo-beta",
			wantModelID: "plamo-beta",
		},
		{
			name:           "returns error when model ID does not exist",
			models:         models,
			modelID:        "plamo-unknown",
			wantError:      true,
			wantErrContain: "plamo-unknown",
		},
		{
			name:      "returns error when model list is empty",
			models:    nil,
			modelID:   "plamo-3.1-prime",
			wantError: true,
		},
		{
			name:      "returns error when model ID is empty",
			models:    models,
			modelID:   "",
			wantError: true,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			selected, err := SelectModelByID(testCase.models, testCase.modelID)
			if testCase.wantError {
				if err == nil {
					t.Fatalf("SelectModelByID() error = nil, want error")
				}
				if testCase.wantErrContain != "" && !strings.Contains(err.Error(), testCase.wantErrContain) {
					t.Errorf("SelectModelByID() error = %q, want substring %q", err.Error(), testCase.wantErrContain)
				}
				return
			}
			if err != nil {
				t.Fatalf("SelectModelByID() error = %v, want nil", err)
			}
			if selected.ID != testCase.wantModelID {
				t.Errorf("SelectModelByID().ID = %q, want %q", selected.ID, testCase.wantModelID)
			}
		})
	}
}

// TestSortModelsForDisplay は表示順ソートと元スライスの非破壊を確認します。
func TestSortModelsForDisplay(t *testing.T) {
	original := []Model{
		{ID: "plamo-beta", Created: nil},
		{ID: "plamo-2.1-prime", Created: int64Pointer(200)},
		{ID: "plamo-3.1-prime", Created: int64Pointer(300)},
		{ID: "plamo-alpha", Created: nil},
		{ID: "plamo-2.0-prime", Created: int64Pointer(200)},
		{ID: "plamo-zero", Created: int64Pointer(0)},
	}
	originalOrder := []string{
		"plamo-beta",
		"plamo-2.1-prime",
		"plamo-3.1-prime",
		"plamo-alpha",
		"plamo-2.0-prime",
		"plamo-zero",
	}

	sorted := SortModelsForDisplay(original)
	wantOrder := []string{
		"plamo-3.1-prime",
		"plamo-2.0-prime",
		"plamo-2.1-prime",
		"plamo-zero",
		"plamo-alpha",
		"plamo-beta",
	}

	gotOrder := make([]string, 0, len(sorted))
	for _, item := range sorted {
		gotOrder = append(gotOrder, item.ID)
	}
	if !slices.Equal(gotOrder, wantOrder) {
		t.Errorf("SortModelsForDisplay() order = %v, want %v", gotOrder, wantOrder)
	}

	afterOrder := make([]string, 0, len(original))
	for _, item := range original {
		afterOrder = append(afterOrder, item.ID)
	}
	if !slices.Equal(afterOrder, originalOrder) {
		t.Errorf("original slice was mutated: got %v, want %v", afterOrder, originalOrder)
	}
}

// TestServiceModelStoreDelegation は Service による ModelStore の委譲と未設定時の動作を確認します。
func TestServiceModelStoreDelegation(t *testing.T) {
	withoutStore := New(&stubAPI{})
	loaded, err := withoutStore.LoadSavedModel()
	if err != nil || loaded != "" {
		t.Fatalf("LoadSavedModel() without store = %q, %v; want empty and nil", loaded, err)
	}
	err = withoutStore.SaveSelectedModel("plamo-3.1-prime")
	if err != nil {
		t.Fatalf("SaveSelectedModel() without store error = %v, want nil", err)
	}

	loadError := errors.New("load failed")
	saveError := errors.New("save failed")
	store := &stubModelStore{
		loadedModelID: "plamo-2.1-prime",
		loadError:     loadError,
		saveError:     saveError,
	}
	withStore := NewWithModelStore(&stubAPI{}, store)

	loaded, err = withStore.LoadSavedModel()
	if loaded != "plamo-2.1-prime" || !errors.Is(err, loadError) {
		t.Errorf("LoadSavedModel() = %q, %v; want plamo-2.1-prime and %v", loaded, err, loadError)
	}

	err = withStore.SaveSelectedModel("plamo-3.1-prime")
	if store.savedModelID != "plamo-3.1-prime" || !errors.Is(err, saveError) {
		t.Errorf("SaveSelectedModel() recorded %q and error %v; want plamo-3.1-prime and %v", store.savedModelID, err, saveError)
	}
}
