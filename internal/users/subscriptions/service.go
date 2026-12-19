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
	return s.repo.Create(ctx, Subscription{uuid.NewV7(), name, credentials})
}
