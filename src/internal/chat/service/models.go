// Package service はチャット機能で使うモデルの取得・選択とメッセージの送信を提供します。
package service

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
)

// Model はモデル一覧の 1 件分の ID と作成時刻を持ちます。
type Model struct {
	ID string
	// Created は Unix 時刻の秒数です。取得元が値を返さなかった場合は nil です。
	Created *int64
}

// API はモデル一覧の取得とチャットメッセージの送信を行うインターフェースです。
type API interface {
	// ListModels はモデルを取得元の順序で返します。
	ListModels(context.Context) ([]Model, error)
	// SendMessage は指定したモデルに 1 件のメッセージを送り、応答テキストを返します。
	SendMessage(ctx context.Context, modelID, prompt string) (string, error)
}

// ModelStore は選択されたモデル ID の永続化を扱うインターフェースです。
type ModelStore interface {
	// LoadSelectedModel は保存済みのモデル ID を返します。未設定の場合は空文字列と nil を返します。
	LoadSelectedModel() (string, error)
	// SaveSelectedModel は選択されたモデル ID を保存します。
	SaveSelectedModel(modelID string) error
}

// Service は API と設定ストアを使ってモデル一覧の取得・選択保存・チャット送信を行います。
type Service struct {
	api        API
	modelStore ModelStore
}

// New は指定された API を使う Service を作成します。
func New(api API) *Service {
	return &Service{api: api}
}

// NewWithModelStore は指定された API とモデル設定ストアを使う Service を作成します。
func NewWithModelStore(api API, modelStore ModelStore) *Service {
	return &Service{
		api:        api,
		modelStore: modelStore,
	}
}

// ListModels は利用可能なモデルを取得元の順序で返します。
func (service *Service) ListModels(ctx context.Context) ([]Model, error) {
	return service.api.ListModels(ctx)
}

// LoadSavedModel は設定ストアから保存済みのモデル ID を読み込みます。
// 設定ストアが未設定の場合は空文字列と nil を返します。
func (service *Service) LoadSavedModel() (string, error) {
	if service.modelStore == nil {
		return "", nil
	}
	return service.modelStore.LoadSelectedModel()
}

// SaveSelectedModel は選択されたモデル ID を設定ストアに保存します。
// 設定ストアが未設定の場合は何もせず nil を返します。
func (service *Service) SaveSelectedModel(modelID string) error {
	if service.modelStore == nil {
		return nil
	}
	return service.modelStore.SaveSelectedModel(modelID)
}

// SelectInitialModel は作成時刻が最新のモデルを返します。
// 作成時刻が同じ場合は、ID の文字列順で最初のモデルを選びます。
func SelectInitialModel(models []Model) (Model, error) {
	if len(models) == 0 {
		return Model{}, errors.New("モデル一覧が空です")
	}

	var selected Model
	for _, candidate := range models {
		if candidate.Created == nil {
			continue
		}
		if selected.Created == nil || *candidate.Created > *selected.Created ||
			(*candidate.Created == *selected.Created && candidate.ID < selected.ID) {
			selected = candidate
		}
	}
	if selected.Created == nil {
		return Model{}, errors.New("モデル一覧の全モデルに作成時刻（created）がありません")
	}
	return selected, nil
}

// SelectInitialModelWithSaved は保存済みのモデル ID が一覧にあればそのモデルを返し、
// 未設定または一覧に存在しない場合は SelectInitialModel にフォールバックします。
func SelectInitialModelWithSaved(models []Model, savedModelID string) (Model, error) {
	if len(models) == 0 {
		return Model{}, errors.New("モデル一覧が空です")
	}

	if savedModelID != "" {
		for _, candidate := range models {
			if candidate.ID == savedModelID {
				return candidate, nil
			}
		}
	}
	return SelectInitialModel(models)
}

// SelectModelByID はモデル一覧から指定された ID に一致するモデルを返します。
// モデル一覧が空の場合、ID が空の場合、または一覧に一致するモデルが存在しない場合はエラーを返します。
func SelectModelByID(models []Model, modelID string) (Model, error) {
	if len(models) == 0 {
		return Model{}, errors.New("モデル一覧が空です")
	}
	if modelID == "" {
		return Model{}, errors.New("モデル ID が指定されていません")
	}
	for _, candidate := range models {
		if candidate.ID == modelID {
			return candidate, nil
		}
	}
	return Model{}, fmt.Errorf("モデル %q は利用可能な一覧にありません", modelID)
}

// SortModelsForDisplay はモデル一覧を表示順に並べ替えた新しいスライスを返します。
// 作成時刻が新しい順とし、同じ作成時刻は ID の昇順、作成時刻がないモデルは末尾に ID の昇順で並べます。
func SortModelsForDisplay(models []Model) []Model {
	sorted := slices.Clone(models)
	slices.SortFunc(sorted, func(left, right Model) int {
		if left.Created != nil && right.Created == nil {
			return -1
		}
		if left.Created == nil && right.Created != nil {
			return 1
		}
		if left.Created != nil && right.Created != nil {
			timestampOrder := cmp.Compare(*right.Created, *left.Created)
			if timestampOrder != 0 {
				return timestampOrder
			}
		}
		return cmp.Compare(left.ID, right.ID)
	})
	return sorted
}
