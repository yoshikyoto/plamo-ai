package service

import "context"

type Model struct {
	ID string
	// Created is the Unix timestamp in seconds, or nil if the API provides no value.
	Created *int64
}

type ModelLister interface {
	ListModels(context.Context) ([]Model, error)
}

type Service struct {
	modelLister ModelLister
}

func New(modelLister ModelLister) *Service {
	return &Service{modelLister: modelLister}
}

func (service *Service) ListModels(ctx context.Context) ([]Model, error) {
	return service.modelLister.ListModels(ctx)
}
