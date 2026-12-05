package service

import "context"

type Model struct {
	ID string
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
