package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"uuid"

	"dev.diomentia.space/muvult/internal/database/sqlite/generated"
	"dev.diomentia.space/muvult/internal/music/provider"
	"dev.diomentia.space/muvult/internal/users/subscriptions"
)

type subscriptionsRepository struct {
	queries *generated.Queries
}

func (repo *subscriptionsRepository) Create(ctx context.Context, s subscriptions.Subscription) error {
	creds, err := s.Credentials.MarshalJSON()
	if err != nil {
		return err
	}

	err = repo.queries.CreateSubscription(ctx, generated.CreateSubscriptionParams{
		ID:          s.ID.String(),
		Name:        s.Name.String(),
		Provider:    string(s.Credentials.Provider()),
		Credentials: creds,
	})
	return err
}

func (repo *subscriptionsRepository) Get(ctx context.Context, id uuid.UUID) (*subscriptions.Subscription, error) {
	sub, err := repo.queries.GetSubscription(ctx, id.String())
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, nil
	case err != nil:
		return nil, err
	}

	providerName, err := provider.ParseName(sub.Provider)
	if err != nil {
		return nil, err
	}

	creds, err := provider.UnmarshalCredentials(providerName, sub.Credentials)
	if err != nil {
		return nil, err
	}

	name, err := subscriptions.NewName(sub.Name)
	if err != nil {
		return nil, err
	}

	return &subscriptions.Subscription{
		ID:          id,
		Name:        name,
		Credentials: creds,
	}, nil
}

func (repo *subscriptionsRepository) Update(ctx context.Context, s subscriptions.Subscription) error {
	creds, err := s.Credentials.MarshalJSON()
	if err != nil {
		return err
	}

	_, err = repo.queries.UpdateSubscription(ctx, generated.UpdateSubscriptionParams{
		ID:          s.ID.String(),
		Name:        s.Name.String(),
		Credentials: creds,
	})
	return err
}

func (repo *subscriptionsRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := repo.queries.DeleteSubscription(ctx, id.String())
	return err
}

var _ subscriptions.Repository = (*subscriptionsRepository)(nil)
