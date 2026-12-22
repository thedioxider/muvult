package subscriptions

import (
	"context"
	"uuid"
)

type Repository interface {
	Create(ctx context.Context, s Subscription) error
	Get(ctx context.Context, id uuid.UUID) (*Subscription, error)
	List(ctx context.Context) ([]Subscription, error)
	Update(ctx context.Context, s Subscription) error
	Delete(ctx context.Context, id uuid.UUID) (bool, error)
}
