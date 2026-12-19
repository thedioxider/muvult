package subscriptions

import (
	"uuid"

	"dev.diomentia.space/muvult/internal/music/provider"
)

type Subscription struct {
	ID          uuid.UUID
	Name        Name
	Credentials provider.Credentials
}
