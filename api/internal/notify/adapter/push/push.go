package push

import (
	"context"

	"github.com/benditandayusaputra/tepati/api/internal/notify/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/webpush"
)

type Sender struct {
	Client webpush.Sender
}

func (s Sender) PublicKey() string {
	return s.Client.PublicKey()
}

func (s Sender) Send(ctx context.Context, subscription usecase.PushSubscription, payload []byte) (int, error) {
	return s.Client.Send(ctx, webpush.Subscription{Endpoint: subscription.Endpoint, P256dh: subscription.P256dh, Auth: subscription.Auth}, payload)
}
