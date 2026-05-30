package main

// @title Chat Service API
// @version 1.0
// @description Chat management HTTP+gRPC API
// @BasePath /api/v1

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/flexi-kanban/chat-service/docs"
	"github.com/flexi-kanban/chat-service/internal/adapters/grpc"
	httpadapter "github.com/flexi-kanban/chat-service/internal/adapters/http"
	kafkapub "github.com/flexi-kanban/chat-service/internal/adapters/kafka"
	moderationadapter "github.com/flexi-kanban/chat-service/internal/adapters/moderation"
	projectservice "github.com/flexi-kanban/chat-service/internal/adapters/projectservice"
	cassandra "github.com/flexi-kanban/chat-service/internal/adapters/repository/cassandra"
	wsadapter "github.com/flexi-kanban/chat-service/internal/adapters/websocket"
	"github.com/flexi-kanban/chat-service/internal/app"
	"github.com/flexi-kanban/chat-service/internal/domain"
	"github.com/flexi-kanban/chat-service/internal/infra/config"
	"github.com/flexi-kanban/chat-service/internal/infra/logger"
	usersync "github.com/flexi-kanban/chat-service/internal/usersync"
	syncpb "github.com/flexi-kanban/chat-service/internal/usersync/pb"
	"github.com/rs/zerolog"
)

// main - точка входа чат-сервиса.
func main() {
	log := logger.New()

	// Загружаем настройки.
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load configuration")
	}

	// Контекст с обработкой сигналов останова.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Сессия Cassandra и репозиторий.
	factory := cassandra.NewSessionFactory(cfg.Cassandra, &log)
	repo, err := cassandra.NewRepository(factory, &log)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to initialise cassandra repository")
	}

	// Издатель событий Kafka.
	publisher := kafkapub.NewPublisher(cfg.Kafka, &log)
	var moderationPublisher *moderationadapter.Publisher
	var moderationConsumer *moderationadapter.Consumer
	if cfg.Moderation.Enabled {
		moderationCfg := moderationadapter.Config{
			Brokers:       cfg.Moderation.Brokers,
			JobsTopic:     cfg.Moderation.JobsTopic,
			ResultsTopic:  cfg.Moderation.ResultsTopic,
			ResultsGroup:  cfg.Moderation.ResultsGroupID,
			SourceService: cfg.Moderation.SourceService,
		}
		moderationPublisher = moderationadapter.NewPublisher(moderationCfg)
		moderationConsumer = moderationadapter.NewConsumer(moderationCfg)
	}

	// Сервис бизнес-логики и адаптеры.
	usecase := app.NewChatUseCase(repo, publisher, moderationPublisher, &log)
	tokenValidator := projectservice.NewTokenValidator(cfg.ProjectService.ValidateURL, cfg.ProjectService.InternalToken, cfg.ProjectService.Timeout)
	wsHub := wsadapter.NewHub()
	var (
		userSyncConsumer    *kafkapub.ProtoConsumer[*syncpb.User]
		userSyncAckProducer *kafkapub.ProtoProducer
	)

	// Автомиграция схемы по запросу с ретраями.
	if cfg.Schema.AutoMigrate {
		retries := cfg.Schema.MigrateRetries
		if retries < 1 {
			retries = 1
		}
		retryDelay := cfg.Schema.MigrateRetryDelay
		if retryDelay <= 0 {
			retryDelay = 5 * time.Second
		}

		var migrateErr error
		for attempt := 1; attempt <= retries; attempt++ {
			log.Info().
				Int("attempt", attempt).
				Int("max_attempts", retries).
				Msg("auto-migrating Cassandra schema")
			migrateErr = usecase.InitializeSchema(ctx)
			if migrateErr == nil {
				break
			}
			if attempt == retries {
				break
			}
			log.Warn().
				Err(migrateErr).
				Dur("retry_in", retryDelay).
				Msg("cassandra schema migration failed, retrying")

			timer := time.NewTimer(retryDelay)
			select {
			case <-ctx.Done():
				timer.Stop()
				log.Fatal().Err(ctx.Err()).Msg("shutdown while waiting for cassandra schema migration")
			case <-timer.C:
			}
		}
		if migrateErr != nil {
			log.Fatal().Err(migrateErr).Msg("failed to auto-migrate cassandra schema")
		}
	}

	// gRPC сервер.
	grpcServer := grpc.NewServer(grpc.Config{
		Address:          cfg.GRPC.Address,
		EnableReflection: cfg.GRPC.EnableReflection,
		EnableUI:         cfg.GRPC.EnableUI,
		UIAddress:        cfg.GRPC.UIAddress,
	}, usecase, wsHub, &log)
	grpcErrCh, err := grpcServer.Start()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to start grpc server")
	}

	// HTTP сервер.
	httpServer := httpadapter.NewServer(httpadapter.Config{
		Address:                     cfg.HTTP.Address,
		ReadTimeout:                 cfg.HTTP.ReadTimeout,
		WriteTimeout:                cfg.HTTP.WriteTimeout,
		ShutdownTimeout:             cfg.HTTP.ShutdownTimeout,
		AllowedOrigins:              cfg.HTTP.AllowedOrigins,
		UserFriendInviteBaseURL:     cfg.HTTP.UserFriendInviteBaseURL,
		WSMaxMessageBytes:           cfg.WS.MaxMessageBytes,
		WSRateLimitPerSec:           cfg.WS.RateLimitPerSec,
		WSSafeModeRefreshInterval:   cfg.WS.SafeModeRefreshInterval,
		ModerationWaitTimeout:       cfg.Moderation.WaitTimeout,
		ModerationPollInterval:      cfg.Moderation.PollInterval,
		AttachmentStorageDir:        cfg.Attachments.StorageDir,
		AttachmentMaxFiles:          cfg.Attachments.MaxFilesPerMessage,
		AttachmentMaxFileBytes:      cfg.Attachments.MaxFileSizeBytes,
		AttachmentMaxTotalBytes:     cfg.Attachments.MaxTotalSizeBytes,
		AttachmentMaxRequestBytes:   cfg.Attachments.MaxRequestBytes,
		AttachmentRetention:         cfg.Attachments.Retention,
		AttachmentMaxStorageBytes:   cfg.Attachments.MaxStorageBytes,
		AttachmentPruneInterval:     cfg.Attachments.PruneInterval,
		ProjectServiceBaseURL:       cfg.ProjectService.BaseURL,
		ProjectServiceInternalToken: cfg.ProjectService.InternalToken,
		UserServiceBaseURL:          cfg.UserService.BaseURL,
		UpstreamTimeout:             cfg.ProjectService.Timeout,
	}, usecase, tokenValidator, cfg.Internal.Token, wsHub, &log)
	usecase.SetModerationResultHandler(httpServer.BroadcastModerationResult)

	syncMode, rawMode, ok := usersync.LoadMode()
	if !ok {
		log.Warn().Str("raw_mode", rawMode).Msg("user-sync: unknown CHAT_USER_SYNC_MODE/USER_SYNC_MODE, defaulting to kafka")
	}
	grpcSyncCfg := usersync.LoadGRPCConfig()
	if syncMode != usersync.ModeDisabled && grpcSyncCfg.FullSyncOnStart {
		startUserSyncBootstrap(ctx, grpcSyncCfg, repo, &log)
	}
	switch syncMode {
	case usersync.ModeKafka:
		syncCfg := usersync.LoadConfig()
		userSyncAckProducer, err = kafkapub.NewProtoProducer(syncCfg.Brokers, syncCfg.AckTopic)
		if err != nil {
			log.Fatal().Err(err).Msg("failed to create user-sync ack producer")
		}
		userSyncConsumer, err = kafkapub.NewProtoConsumer(syncCfg.Brokers, syncCfg.GroupID, syncCfg.Topic, func() *syncpb.User {
			return &syncpb.User{}
		})
		if err != nil {
			log.Fatal().Err(err).Msg("failed to create user-sync consumer")
		}
		userSyncHandler := usersync.NewHandler(repo, userSyncAckProducer, func(_ *domain.UserProfile, current domain.UserProfile) {
			go httpServer.BroadcastUserProfileUpdate(current)
		})
		go func() {
			if err := userSyncConsumer.ConsumeWithKey(ctx, userSyncHandler.HandleMessage); err != nil && !errors.Is(err, context.Canceled) {
				log.Error().Err(err).Msg("user-sync consumer error")
			}
		}()
		log.Info().Str("mode", "kafka").Msg("user-sync enabled")
	case usersync.ModeDisabled:
		log.Info().Msg("user-sync disabled")
	}

	httpErrCh := httpServer.Start()

	if moderationConsumer != nil {
		go func() {
			if err := moderationConsumer.Consume(ctx, usecase.ApplyModerationResult); err != nil && !errors.Is(err, context.Canceled) {
				log.Error().Err(err).Msg("moderation consumer error")
			}
		}()
	}

	log.Info().Msg("chat service started")

	// Ожидание сигнала останова или ошибки сервера.
	select {
	case <-ctx.Done():
		log.Info().Msg("shutdown signal received")
	case err := <-grpcErrCh:
		if err != nil {
			log.Error().Err(err).Msg("grpc server error")
		}
		stop()
	case err := <-httpErrCh:
		if err != nil {
			log.Error().Err(err).Msg("http server error")
		}
		stop()
	}

	// Грациозное завершение.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	grpcServer.GracefulStop()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("http shutdown error")
	}

	if err := publisher.Close(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("kafka publisher shutdown error")
	}
	if moderationPublisher != nil {
		if err := moderationPublisher.Close(shutdownCtx); err != nil {
			log.Error().Err(err).Msg("moderation publisher shutdown error")
		}
	}
	if moderationConsumer != nil {
		if err := moderationConsumer.Close(); err != nil {
			log.Error().Err(err).Msg("moderation consumer shutdown error")
		}
	}
	if userSyncConsumer != nil {
		if err := userSyncConsumer.Close(); err != nil {
			log.Error().Err(err).Msg("user-sync consumer shutdown error")
		}
	}
	if userSyncAckProducer != nil {
		if err := userSyncAckProducer.Close(); err != nil {
			log.Error().Err(err).Msg("user-sync ack producer shutdown error")
		}
	}
	repo.Close()
	log.Info().Msg("shutdown complete")
	os.Exit(0)
}

func startUserSyncBootstrap(ctx context.Context, cfg usersync.GRPCConfig, repo *cassandra.Repository, log *zerolog.Logger) {
	if repo == nil || !cfg.FullSyncOnStart {
		return
	}
	retryInterval := cfg.PollInterval
	if retryInterval <= 0 {
		retryInterval = 30 * time.Second
	}

	go func() {
		for {
			client, err := usersync.NewGRPCClient(cfg)
			if err != nil {
				if log != nil {
					log.Warn().Err(err).Dur("retry_in", retryInterval).Msg("user-sync grpc bootstrap dial failed")
				}
			} else {
				_, upserted, err := client.SyncOnce(ctx, repo, true, "")
				closeErr := client.Close()
				if err == nil {
					if closeErr != nil && log != nil {
						log.Warn().Err(closeErr).Msg("user-sync grpc bootstrap close failed")
					}
					if log != nil {
						log.Info().Int("upserted", upserted).Msg("user-sync grpc bootstrap completed")
					}
					return
				}
				if log != nil {
					log.Warn().Err(err).Dur("retry_in", retryInterval).Msg("user-sync grpc bootstrap failed")
					if closeErr != nil {
						log.Warn().Err(closeErr).Msg("user-sync grpc bootstrap close failed")
					}
				}
			}
			timer := time.NewTimer(retryInterval)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}
	}()
}
