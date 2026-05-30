package kafka

import (
	"context"
	"sync"
	"time"

	"github.com/flexi-kanban/chat-service/internal/ports"
	chatevent "github.com/flexi-kanban/chat-service/proto/gen/chat/event/v1"
	"github.com/rs/zerolog"
	kafka "github.com/segmentio/kafka-go"
	"google.golang.org/protobuf/proto"
)

var _ ports.ChatEventPublisher = (*Publisher)(nil)

// Config - настройки Kafka для публикатора.
type Config struct {
	// Brokers - список брокеров Kafka.
	Brokers []string
	// Topic - тема для событий чата.
	Topic string
	// BatchSize - размер пакета при отправке.
	BatchSize int
	// BatchTimeout - таймаут формирования пакета.
	BatchTimeout time.Duration
	// BatchBytes - максимальный размер пакета (bytes).
	BatchBytes int64
	// RequiredAcks - требуемый уровень подтверждения.
	RequiredAcks kafka.RequiredAcks
	// AsyncWorkers - количество воркер-горутин.
	AsyncWorkers int
	// MaxAttempts - количество попыток отправки.
	MaxAttempts int
	// WriteTimeout - таймаут записи.
	WriteTimeout time.Duration
	// ReadTimeout - таймаут чтения.
	ReadTimeout time.Duration
}

// Publisher - асинхронный публикатор для Kafka.
type Publisher struct {
	// writer - низкоуровневый клиент записи Kafka.
	writer *kafka.Writer
	// queue - очередь заданий на публикацию.
	queue chan publishJob
	// wg - ожидание воркер-горутин.
	wg sync.WaitGroup
	// log - логгер.
	log *zerolog.Logger
}

type publishJob struct {
	// ctx - контекст отправки.
	ctx context.Context
	// event - событие для публикации.
	event *chatevent.ChatEvent
	// done - канал завершения.
	done chan error
}

// NewPublisher - создает асинхронный публикатор с воркер-горутинами.
func NewPublisher(cfg Config, log *zerolog.Logger) *Publisher {
	l := log
	if l == nil {
		noop := zerolog.Nop()
		l = &noop
	}

	// Собираем объект записи Kafka с базовыми настройками.
	writer := &kafka.Writer{
		Addr:         kafka.TCP(cfg.Brokers...),
		Topic:        cfg.Topic,
		BatchSize:    cfg.BatchSize,
		BatchTimeout: cfg.BatchTimeout,
		BatchBytes:   cfg.BatchBytes,
		RequiredAcks: cfg.RequiredAcks,
		MaxAttempts:  cfg.MaxAttempts,
		WriteTimeout: cfg.WriteTimeout,
		ReadTimeout:  cfg.ReadTimeout,
		Async:        false,
	}

	if writer.BatchSize == 0 {
		writer.BatchSize = 1
	}
	if writer.BatchBytes == 0 {
		writer.BatchBytes = 1_048_576
	}
	if writer.BatchTimeout == 0 {
		writer.BatchTimeout = 10 * time.Millisecond
	}
	if writer.MaxAttempts <= 0 {
		writer.MaxAttempts = 10
	}
	if writer.WriteTimeout <= 0 {
		writer.WriteTimeout = 10 * time.Second
	}
	if writer.ReadTimeout <= 0 {
		writer.ReadTimeout = 10 * time.Second
	}
	if cfg.AsyncWorkers <= 0 {
		cfg.AsyncWorkers = 2
	}

	p := &Publisher{
		writer: writer,
		queue:  make(chan publishJob, cfg.AsyncWorkers*4),
		log:    l,
	}
	p.startWorkers(cfg.AsyncWorkers)
	return p
}

// startWorkers - запускает воркер-горутины для очереди.
func (p *Publisher) startWorkers(workers int) {
	for i := 0; i < workers; i++ {
		p.wg.Add(1)
		go func(idx int) {
			defer p.wg.Done()
			for job := range p.queue {
				// Пишем событие и возвращаем результат.
				if err := p.write(job.ctx, job.event); err != nil {
					job.done <- err
				} else {
					job.done <- nil
				}
			}
		}(i)
	}
}

// write - сериализирует событие и отправляет в Kafka.
func (p *Publisher) write(ctx context.Context, event *chatevent.ChatEvent) error {
	payload, err := proto.Marshal(event)
	if err != nil {
		return err
	}
	msg := kafka.Message{
		Key:   []byte(event.GetChatId()),
		Value: payload,
		Time:  time.Now().UTC(),
	}
	return p.writer.WriteMessages(ctx, msg)
}

// Publish - ставит событие в очередь на отправку.
func (p *Publisher) Publish(ctx context.Context, event *chatevent.ChatEvent) error {
	if event == nil {
		return nil
	}
	done := make(chan error, 1)
	job := publishJob{ctx: ctx, event: event, done: done}

	// Очередь на обработку.
	select {
	case <-ctx.Done():
		return ctx.Err()
	case p.queue <- job:
	}

	// Ждем ответа воркера.
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Close - мягко закрывает очередь и объект записи.
func (p *Publisher) Close(ctx context.Context) error {
	close(p.queue)
	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-ctx.Done():
		return ctx.Err()
	}

	return p.writer.Close()
}
