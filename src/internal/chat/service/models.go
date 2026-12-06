// Package service はチャット機能で使うモデル一覧の取得を提供します。
package service

import "context"

// Model はモデル一覧の 1 件分の ID と作成時刻を持ちます。
type Model struct {
	ID string
	// Created は Unix 時刻の秒数です。取得元が値を返さなかった場合は nil です。
	Created *int64
}

// ModelLister は利用可能なモデルの一覧を取得するためのインターフェースです。
type ModelLister interface {
	// ListModels はモデルを取得元の順序で返します。
	ListModels(context.Context) ([]Model, error)
}

// Service は ModelLister を使ってチャット用のモデル一覧を取得します。
type Service struct {
	modelLister ModelLister
}

// New は指定された ModelLister を使う Service を作成します。
func New(modelLister ModelLister) *Service {
	return &Service{modelLister: modelLister}
}

// ListModels は利用可能なモデルを取得元の順序で返します。
func (service *Service) ListModels(ctx context.Context) ([]Model, error) {
	return service.modelLister.ListModels(ctx)
}
