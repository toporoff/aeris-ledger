package main

import (
	"context"
	"os"

	"github.com/toporoff/go-ledger-core/foundation/logger"
	"github.com/toporoff/go-ledger-core/foundation/otel"
)

// tag is set at compile time via -ldflags.
var tag = "develop"

func main() {
	var log *logger.Logger

	events := logger.Events{
		Error: func(ctx context.Context, r logger.Record) {
			log.Info(ctx, "******* SEND ALERT *******")
		},
	}

	log = logger.NewWithEvents(os.Stdout, logger.LevelInfo, "LEDGER", otel.GetTraceID, events)

	// -------------------------------------------------------------------------

	ctx := context.Background()

	if err := run(ctx, log); err != nil {
		log.Error(ctx, "startup", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, log *logger.Logger) error {
	log.Info(ctx, "Running ledger")

	return nil
}
