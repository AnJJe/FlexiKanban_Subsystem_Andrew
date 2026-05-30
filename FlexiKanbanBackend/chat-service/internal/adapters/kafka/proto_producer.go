package kafka

import (
	"context"
	"fmt"
	"sync"
	"time"

	kafka "github.com/segmentio/kafka-go"
	"google.golang.org/protobuf/proto"
)

const (
	defaultProtoProducerWorkers       = 2
	defaultProtoProducerQueueCapacity = 256
)

type protoProduceJob struct {
	ctx      context.Context
	key      []byte
	msg      proto.Message
	onResult func(error)
}

// ProtoProducer writes protobuf messages to Kafka.
type ProtoProducer struct {
	writer *kafka.Writer
	jobs   chan protoProduceJob
	wg     sync.WaitGroup
	mu     sync.RWMutex
	closed bool
}

// NewProtoProducer constructs a protobuf Kafka producer.
func NewProtoProducer(brokers []string, topic string) (*ProtoProducer, error) {
	if len(brokers) == 0 {
		return nil, fmt.Errorf("kafka brokers are required")
	}
	if topic == "" {
		return nil, fmt.Errorf("kafka topic is required")
	}
	producer := &ProtoProducer{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Topic:        topic,
			BatchSize:    1,
			BatchBytes:   1 << 20,
			BatchTimeout: 10 * time.Millisecond,
			WriteTimeout: 10 * time.Second,
			ReadTimeout:  10 * time.Second,
			RequiredAcks: kafka.RequireAll,
			Async:        false,
		},
		jobs: make(chan protoProduceJob, defaultProtoProducerQueueCapacity),
	}
	producer.startWorkers(defaultProtoProducerWorkers)
	return producer, nil
}

// Produce writes a protobuf message to Kafka.
func (p *ProtoProducer) Produce(ctx context.Context, key []byte, msg proto.Message) error {
	if p == nil || p.writer == nil || msg == nil {
		return nil
	}
	payload, err := proto.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal protobuf payload: %w", err)
	}
	return p.writer.WriteMessages(ctx, kafka.Message{
		Key:   key,
		Value: payload,
		Time:  time.Now().UTC(),
	})
}

// ProduceAsync enqueues a protobuf message for background delivery.
func (p *ProtoProducer) ProduceAsync(ctx context.Context, key []byte, msg proto.Message, onResult func(error)) error {
	if p == nil || p.writer == nil {
		return fmt.Errorf("proto producer is not configured")
	}
	if msg == nil {
		return fmt.Errorf("protobuf message is nil")
	}

	p.mu.RLock()
	if p.closed {
		p.mu.RUnlock()
		return fmt.Errorf("proto producer is closed")
	}
	job := protoProduceJob{
		ctx:      ctx,
		key:      append([]byte(nil), key...),
		msg:      msg,
		onResult: onResult,
	}

	select {
	case <-ctx.Done():
		p.mu.RUnlock()
		return ctx.Err()
	case p.jobs <- job:
		p.mu.RUnlock()
		return nil
	}
}

func (p *ProtoProducer) startWorkers(workers int) {
	if p == nil || workers <= 0 {
		return
	}

	for range workers {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			for job := range p.jobs {
				err := p.Produce(job.ctx, job.key, job.msg)
				if job.onResult != nil {
					job.onResult(err)
				}
			}
		}()
	}
}

// Close closes the Kafka writer.
func (p *ProtoProducer) Close() error {
	if p == nil || p.writer == nil {
		return nil
	}

	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	if p.jobs != nil {
		close(p.jobs)
	}
	p.mu.Unlock()

	p.wg.Wait()
	return p.writer.Close()
}
