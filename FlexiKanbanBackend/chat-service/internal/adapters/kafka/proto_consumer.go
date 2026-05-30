package kafka

import (
	"context"
	"fmt"
	"time"

	kafka "github.com/segmentio/kafka-go"
	"google.golang.org/protobuf/proto"
)

// ProtoConsumer reads protobuf messages from Kafka.
type ProtoConsumer[T proto.Message] struct {
	reader     *kafka.Reader
	newMessage func() T
}

// NewProtoConsumer constructs a protobuf Kafka consumer.
func NewProtoConsumer[T proto.Message](brokers []string, groupID, topic string, newMessage func() T) (*ProtoConsumer[T], error) {
	if len(brokers) == 0 {
		return nil, fmt.Errorf("kafka brokers are required")
	}
	if groupID == "" {
		return nil, fmt.Errorf("kafka group id is required")
	}
	if topic == "" {
		return nil, fmt.Errorf("kafka topic is required")
	}
	if newMessage == nil {
		return nil, fmt.Errorf("protobuf factory is required")
	}
	return &ProtoConsumer[T]{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:        brokers,
			GroupID:        groupID,
			Topic:          topic,
			MinBytes:       1,
			MaxBytes:       1 << 20,
			CommitInterval: 0,
			StartOffset:    kafka.FirstOffset,
			MaxWait:        500 * time.Millisecond,
		}),
		newMessage: newMessage,
	}, nil
}

// ConsumeWithKey reads protobuf messages until context cancellation.
func (c *ProtoConsumer[T]) ConsumeWithKey(ctx context.Context, handler func(context.Context, []byte, T) error) error {
	if c == nil || c.reader == nil {
		return fmt.Errorf("proto consumer is not configured")
	}
	if handler == nil {
		return nil
	}
	for {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			return err
		}
		payload := c.newMessage()
		if err := proto.Unmarshal(msg.Value, payload); err != nil {
			if commitErr := c.reader.CommitMessages(ctx, msg); commitErr != nil {
				return fmt.Errorf("commit invalid protobuf message: %w", commitErr)
			}
			continue
		}
		if err := handler(ctx, msg.Key, payload); err != nil {
			return err
		}
		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			return fmt.Errorf("commit protobuf message: %w", err)
		}
	}
}

// Close closes the Kafka reader.
func (c *ProtoConsumer[T]) Close() error {
	if c == nil || c.reader == nil {
		return nil
	}
	return c.reader.Close()
}
