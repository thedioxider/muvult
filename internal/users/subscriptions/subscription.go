package subscriptions

import (
	"uuid"

	"dev.diomentia.space/muvult/internal/music/provider"
)

type Subscription struct {
	ID       uuid.UUID
	Name     string
	Provider provider.Name
	Client   provider.Client `json:"-"`
}
