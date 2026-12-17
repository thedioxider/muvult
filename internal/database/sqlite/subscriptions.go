package sqlite

import (
	"context"
	"database/sql"
	"encoding/json/v2"
	"errors"
	"fmt"
	"uuid"

	"dev.diomentia.space/muvult/internal/database/sqlite/generated"
	"dev.diomentia.space/muvult/internal/music/provider"
	"dev.diomentia.space/muvult/internal/music/provider/deezer"
	"dev.diomentia.space/muvult/internal/users/subscriptions"
)

type subscriptionsRepo struct {
	queries *generated.Queries
}

func (repo *subscriptionsRepo) Create(ctx context.Context, s subscriptions.Subscription) error {
	creds, err := json.Marshal(s.Client.Credentials())
	if err != nil {
		return err
	}

	err = repo.queries.CreateSubscription(ctx, generated.CreateSubscriptionParams{
		ID:          s.ID.String(),
		Name:        s.Name,
		Provider:    string(s.Provider),
		Credentials: creds,
	})
	return err
}

func (repo *subscriptionsRepo) Get(ctx context.Context, id uuid.UUID) (*subscriptions.Subscription, error) {
	sub, err := repo.queries.GetSubscription(ctx, id.String())
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, nil
	case err != nil:
		return nil, err
	}

	providerName := provider.Name(sub.Provider)

	client, err := newClient(providerName, sub.Credentials)
	if err != nil {
		return nil, err
	}

	return &subscriptions.Subscription{
		ID:       id,
		Name:     sub.Name,
		Provider: providerName,
		Client:   client,
	}, nil
}

func (repo *subscriptionsRepo) Update(ctx context.Context, s subscriptions.Subscription) error {
	creds, err := json.Marshal(s.Client.Credentials())
	if err != nil {
		return err
	}

	_, err = repo.queries.UpdateSubscription(ctx, generated.UpdateSubscriptionParams{
		ID:          s.ID.String(),
		Name:        s.Name,
		Credentials: creds,
	})
	return err
}

func (repo *subscriptionsRepo) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := repo.queries.DeleteSubscription(ctx, id.String())
	return err
}

func newClient(name provider.Name, data []byte) (client provider.Client, err error) {
	switch name {
	case provider.Deezer:
		var credentials deezer.Credentials
		err = json.Unmarshal(data, &credentials)
		if err != nil {
			return
		}
		client, err = deezer.NewClient(credentials)
		if err != nil {
			return
		}
	}

	err = fmt.Errorf("no such provider: %s", name)
	return
}

var _ subscriptions.Repo = (*subscriptionsRepo)(nil)
