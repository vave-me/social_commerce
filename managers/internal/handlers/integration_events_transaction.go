package handlers

import (
	"context"
	"database/sql"
	"fmt"
	"middleman/internal/am"
	"middleman/internal/di"
	"middleman/managers/internal/constants"
)

func RegisterIntegrationEventHandlersTx(container di.Container) error {
	rawMsgHandler := am.MessageHandlerFunc(func(ctx context.Context, msg am.IncomingMessage) (err error) {
		// Log when raw message is received
		fmt.Printf("[MANAGERS] Raw message received: ID=%s, Name=%s\n", msg.ID(), msg.MessageName())
		
		ctx = container.Scoped(ctx)
		defer func(tx *sql.Tx) {
			if p := recover(); p != nil {
				fmt.Printf("[MANAGERS] PANIC in handler: %v\n", p)
				_ = tx.Rollback()
				panic(p)
			} else if err != nil {
				fmt.Printf("[MANAGERS] Error in handler, rolling back: %v\n", err)
				_ = tx.Rollback()
			} else {
				fmt.Printf("[MANAGERS] Handler completed successfully, committing\n")
				err = tx.Commit()
			}
		}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

		fmt.Printf("[MANAGERS] Getting integration event handler from DI container\n")
		handler := di.Get(ctx, constants.IntegrationEventHandlersKey).(am.MessageHandler)
		fmt.Printf("[MANAGERS] Calling HandleMessage on handler\n")
		return handler.HandleMessage(ctx, msg)
	})

	subscriber := container.Get(constants.MessageSubscriberKey).(am.MessageSubscriber)

	return RegisterIntegrationEventHandlers(subscriber, rawMsgHandler)
}
