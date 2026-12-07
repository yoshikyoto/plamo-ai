// Package service はチャット機能で使うモデルの取得・選択とメッセージの送信を提供します。
package service

import (
	"context"
	"errors"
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

// Service は API を使ってモデル一覧の取得とチャットメッセージの送信を行います。
type Service struct {
	api API
}

// New は指定された API を使う Service を作成します。
func New(api API) *Service {
	return &Service{api: api}
}

// ListModels は利用可能なモデルを取得元の順序で返します。
func (service *Service) ListModels(ctx context.Context) ([]Model, error) {
	return service.api.ListModels(ctx)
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
