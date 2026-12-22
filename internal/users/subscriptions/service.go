package subscriptions

import (
	"context"
	"uuid"

	"dev.diomentia.space/muvult/internal/music/provider"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, name Name, credentials provider.Credentials) error {
	// TODO: Forbid subscriptions with duplicate credentials
	return s.repo.Create(ctx, Subscription{uuid.NewV7(), name, credentials})
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (*Subscription, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]Subscription, error) {
	return s.repo.List(ctx)
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) (bool, error) {
	return s.repo.Delete(ctx, id)
}
