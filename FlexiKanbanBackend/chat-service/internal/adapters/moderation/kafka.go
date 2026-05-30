package moderation

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/flexi-kanban/chat-service/internal/domain"
	kafka "github.com/segmentio/kafka-go"
)

type Config struct {
	Brokers       []string
	JobsTopic     string
	ResultsTopic  string
	ResultsGroup  string
	SourceService string
}

type Publisher struct {
	writer        *kafka.Writer
	sourceService string
}

func NewPublisher(cfg Config) *Publisher {
	return &Publisher{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(cfg.Brokers...),
			Topic:        cfg.JobsTopic,
			RequiredAcks: kafka.RequireAll,
			BatchTimeout: 10 * time.Millisecond,
			BatchBytes:   1_048_576,
			MaxAttempts:  10,
			WriteTimeout: 10 * time.Second,
			ReadTimeout:  10 * time.Second,
		},
		sourceService: strings.TrimSpace(cfg.SourceService),
	}
}

func (p *Publisher) PublishModeration(ctx context.Context, job domain.ModerationJob) error {
	if p == nil || p.writer == nil {
		return nil
	}
	if strings.TrimSpace(job.SourceService) == "" {
		job.SourceService = p.sourceService
	}
	payload, err := json.Marshal(job)
	if err != nil {
		return err
	}
	key := []byte(fmt.Sprintf("%s:%s:%s", job.SourceService, job.EntityType, job.EntityID))
	return p.writer.WriteMessages(ctx, kafka.Message{
		Key:   key,
		Value: payload,
		Time:  time.Now().UTC(),
	})
}

func (p *Publisher) Close(ctx context.Context) error {
	if p == nil || p.writer == nil {
		return nil
	}
	return p.writer.Close()
}

type Consumer struct {
	reader *kafka.Reader
}

func NewConsumer(cfg Config) *Consumer {
	return &Consumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:        cfg.Brokers,
			GroupID:        cfg.ResultsGroup,
			Topic:          cfg.ResultsTopic,
			StartOffset:    kafka.FirstOffset,
			MinBytes:       1,
			MaxBytes:       1_048_576,
			MaxWait:        500 * time.Millisecond,
			CommitInterval: 0,
		}),
	}
}

func (c *Consumer) Consume(ctx context.Context, handler func(context.Context, domain.ModerationResult) error) error {
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			return err
		}
		var result domain.ModerationResult
		if err := json.Unmarshal(msg.Value, &result); err != nil {
			log.Printf("moderation consumer: invalid payload on topic=%s partition=%d offset=%d: %v",
				msg.Topic, msg.Partition, msg.Offset, err)
			if commitErr := c.reader.CommitMessages(ctx, msg); commitErr != nil {
				log.Printf("moderation consumer: commit failed after invalid payload: %v", commitErr)
				return commitErr
			}
			continue
		}
		if err := handler(ctx, result); err != nil {
			log.Printf("moderation consumer: handler failed, message will be retried topic=%s partition=%d offset=%d: %v",
				msg.Topic, msg.Partition, msg.Offset, err)
			continue
		}
		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			log.Printf("moderation consumer: commit failed topic=%s partition=%d offset=%d: %v",
				msg.Topic, msg.Partition, msg.Offset, err)
			return err
		}
	}
}

func (c *Consumer) Close() error {
	if c == nil || c.reader == nil {
		return nil
	}
	return c.reader.Close()
}
