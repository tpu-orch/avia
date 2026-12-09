package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	kafkago "github.com/segmentio/kafka-go"
)

type CommandHandler interface {
	ReserveTicket(ctx context.Context, ticketID int64, compositeBookingID int64) error
	CancelTicket(ctx context.Context, ticketID int64, compositeBookingID int64) error
}

type Consumer struct {
	reader       *kafkago.Reader
	reserveTopic string
	handler      CommandHandler
}

func NewConsumer(brokers []string, reserveTopic, cancelTopic, groupID string, handler CommandHandler) *Consumer {
	return &Consumer{
		reader: kafkago.NewReader(kafkago.ReaderConfig{
			Brokers:     brokers,
			GroupTopics: []string{reserveTopic, cancelTopic},
			GroupID:     groupID,
			ErrorLogger: kafkago.LoggerFunc(log.Printf),
		}),
		reserveTopic: reserveTopic,
		handler:      handler,
	}
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}

type TicketCommand struct {
	CompositeBookingID int64 `json:"compositeBookingId"`
	TicketID           int64 `json:"ticketId"`
}

func (c *Consumer) Run(ctx context.Context) error {
	for {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return err
			}
			log.Printf("read kafka message: %v", err)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(5 * time.Second):
			}
			continue
		}

		var cmd TicketCommand
		if err := json.Unmarshal(msg.Value, &cmd); err != nil {
			// shortcut: malformed commands are only logged, add a DLQ if external producers need error recovery.
			log.Printf("discard malformed kafka command topic=%s offset=%d: %v", msg.Topic, msg.Offset, err)
		} else if cmd.TicketID <= 0 || cmd.CompositeBookingID <= 0 {
			log.Printf("discard kafka command with invalid IDs topic=%s offset=%d", msg.Topic, msg.Offset)
		} else {
			process := c.handler.CancelTicket
			if msg.Topic == c.reserveTopic {
				process = c.handler.ReserveTicket
			}
			if err := process(ctx, cmd.TicketID, cmd.CompositeBookingID); err != nil {
				return fmt.Errorf("process kafka command topic=%s offset=%d: %w", msg.Topic, msg.Offset, err)
			}
		}

		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			return fmt.Errorf("commit kafka message: %w", err)
		}
	}
}
