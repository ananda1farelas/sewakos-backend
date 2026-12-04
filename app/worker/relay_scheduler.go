package worker

import (
	"context"
	"log"
	"time"
)

func StartOutboxRelay(
	ctx context.Context,
	relay *OutboxRelay,
	logger *log.Logger,
) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	logger.Println("outbox relay started")

	for {
		select {
		case <-ctx.Done():
			logger.Println("outbox relay stopped")
			return

		case <-ticker.C:
			if err := relay.Relay(ctx); err != nil {
				logger.Printf("outbox relay error: %v", err)
			}
		}
	}
}
