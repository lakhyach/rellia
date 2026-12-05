package relay

import (
	"context"
	"errors"
	"testing"
	"time"

	postgres "github.com/lakhyach/rellia/internal/store/postgres"
)

type cancellationPublisher struct{}

func (cancellationPublisher) Publish(ctx context.Context, _ []postgres.RelayRow) error {
	<-ctx.Done()
	return ctx.Err()
}

func TestPublishWithTimeoutCancelsStalledPublisher(t *testing.T) {
	err := publishWithTimeout(context.Background(), 20*time.Millisecond, cancellationPublisher{}, nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("publish error = %v, want deadline exceeded", err)
	}
}

func TestPublishWithTimeoutHonorsParentCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := publishWithTimeout(ctx, time.Second, cancellationPublisher{}, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("publish error = %v, want canceled", err)
	}
}
