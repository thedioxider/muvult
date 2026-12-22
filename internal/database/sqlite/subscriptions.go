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
	rawSub, err := repo.queries.GetSubscription(ctx, id.String())
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, nil
	case err != nil:
		return nil, err
	}

	sub, err := parseSubscription(rawSub)
	if err != nil {
		return nil, err
	}

	return sub, nil
}

func (repo *subscriptionsRepository) List(ctx context.Context) ([]subscriptions.Subscription, error) {
	rawSubs, err := repo.queries.ListSubscriptions(ctx)
	if err != nil {
		return nil, err
	}

	subs := make([]subscriptions.Subscription, len(rawSubs))
	for i, rawSub := range rawSubs {
		sub, err := parseSubscription(rawSub)
		if err != nil {
			return nil, err
		}
		subs[i] = *sub
	}

	return subs, nil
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

func (repo *subscriptionsRepository) Delete(ctx context.Context, id uuid.UUID) (bool, error) {
	n, err := repo.queries.DeleteSubscription(ctx, id.String())
	return n > 0, err
}

func parseSubscription(raw generated.Subscription) (*subscriptions.Subscription, error) {
	id, err := uuid.Parse(raw.ID)
	if err != nil {
		return nil, err
	}

	providerName, err := provider.ParseName(raw.Provider)
	if err != nil {
		return nil, err
	}

	creds, err := provider.UnmarshalCredentials(providerName, raw.Credentials)
	if err != nil {
		return nil, err
	}

	name, err := subscriptions.NewName(raw.Name)
	if err != nil {
		return nil, err
	}

	return &subscriptions.Subscription{
		ID:          id,
		Name:        name,
		Credentials: creds,
	}, nil
}
