package worker

import (
	"context"
	"fmt"
	"log"

	"github.com/hibiken/asynq"
)

func RunNotificationServer(
	ctx context.Context,
	server *asynq.Server,
	mux *asynq.ServeMux,
	relay *OutboxRelay,
	logger *log.Logger,
) error {
	if err := server.Start(mux); err != nil {
		return fmt.Errorf("failed to start notification server: %w", err)
	}

	logger.Println("notification server started")

	go StartOutboxRelay(ctx, relay, logger)

	<-ctx.Done()

	logger.Println("shutting down notification server")
	server.Shutdown()

	return nil
}
