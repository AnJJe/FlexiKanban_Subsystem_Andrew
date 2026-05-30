package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/flexi-kanban/chat-service/internal/adapters/kafka"
	cassandra "github.com/flexi-kanban/chat-service/internal/adapters/repository/cassandra"
	kafkago "github.com/segmentio/kafka-go"
)

// Config - настройки чат-сервиса.
type Config struct {
	// HTTP - настройки HTTP сервера.
	HTTP struct {
		// Address - адрес HTTP сервера.
		Address string
		// ReadTimeout - таймаут чтения.
		ReadTimeout time.Duration
		// WriteTimeout - таймаут записи.
		WriteTimeout time.Duration
		// ShutdownTimeout - таймаут грациозного останова.
		ShutdownTimeout time.Duration
		// AllowedOrigins - список разрешенных источников для CORS.
		AllowedOrigins []string
		// UserFriendInviteBaseURL - базовый URL friend-invite/deep-link для user-chat.
		UserFriendInviteBaseURL string
	}
	// WS - настройки вебсокета.
	WS struct {
		// MaxMessageBytes - лимит размера сообщения.
		MaxMessageBytes int
		// RateLimitPerSec - лимит сообщений в секунду.
		RateLimitPerSec int
		// SafeModeRefreshInterval - период фоновой перепроверки safe-mode для websocket-клиентов.
		SafeModeRefreshInterval time.Duration
	}
	// Attachments - настройки файловых вложений.
	Attachments struct {
		// StorageDir - каталог хранения вложений.
		StorageDir string
		// MaxFilesPerMessage - максимум файлов на одно сообщение.
		MaxFilesPerMessage int
		// MaxFileSizeBytes - максимум размера одного файла.
		MaxFileSizeBytes int64
		// MaxTotalSizeBytes - максимум суммарного размера файлов.
		MaxTotalSizeBytes int64
		// MaxRequestBytes - максимум размера multipart-запроса.
		MaxRequestBytes int64
		// Retention - срок хранения файлов.
		Retention time.Duration
		// MaxStorageBytes - общий лимит диска под вложения.
		MaxStorageBytes int64
		// PruneInterval - интервал фоновой очистки.
		PruneInterval time.Duration
	}
	// ProjectService - настройки взаимодействия с сервисом проектов.
	ProjectService struct {
		// BaseURL - базовый URL сервиса проектов для proxy-запросов к аватарам.
		BaseURL string
		// ValidateURL - эндпоинт валидации токена.
		ValidateURL string
		// InternalToken - внутренний токен для запросов.
		InternalToken string
		// Timeout - таймаут HTTP запроса.
		Timeout time.Duration
	}
	// UserService - настройки взаимодействия с сервисом пользователей.
	UserService struct {
		// BaseURL - базовый URL сервиса пользователей для proxy-запросов к аватарам.
		BaseURL string
	}
	// Internal - внутренние настройки.
	Internal struct {
		// Token - внутренний токен чат-сервиса.
		Token string
	}
	// GRPC - настройки gRPC сервера.
	GRPC struct {
		// Address - адрес gRPC сервера.
		Address string
		// EnableReflection - включает рефлексию.
		EnableReflection bool
		// EnableUI - включает grpcui.
		EnableUI bool
		// UIAddress - адрес grpcui.
		UIAddress string
	}
	// Cassandra - настройки Cassandra.
	Cassandra cassandra.Config
	// Kafka - настройки публикатора Kafka.
	Kafka kafka.Config
	// Moderation - настройки kafka-пайплайна модерации.
	Moderation struct {
		Enabled        bool
		Brokers        []string
		JobsTopic      string
		ResultsTopic   string
		ResultsGroupID string
		SourceService  string
		WaitTimeout    time.Duration
		PollInterval   time.Duration
	}
	// Schema - настройки миграции схемы Cassandra.
	Schema struct {
		// AutoMigrate - включает автомиграцию.
		AutoMigrate bool
		// MigrateRetries - количество попыток автомиграции.
		MigrateRetries int
		// MigrateRetryDelay - задержка между попытками автомиграции.
		MigrateRetryDelay time.Duration
	}
}

// Load - читает настройки из окружения.
func Load() (Config, error) {
	cfg := Config{}

	// HTTP настройки.
	cfg.HTTP.Address = getEnv("CHAT_HTTP_ADDR", ":8086")
	cfg.HTTP.ReadTimeout = getDurationEnv("CHAT_HTTP_READ_TIMEOUT", 5*time.Second)
	cfg.HTTP.WriteTimeout = getDurationEnv("CHAT_HTTP_WRITE_TIMEOUT", 10*time.Second)
	cfg.HTTP.ShutdownTimeout = getDurationEnv("CHAT_HTTP_SHUTDOWN_TIMEOUT", 5*time.Second)
	cfg.HTTP.AllowedOrigins = splitAndTrim(getEnv("CHAT_ALLOWED_ORIGINS", ""))
	cfg.HTTP.UserFriendInviteBaseURL = getEnv("CHAT_USER_FRIEND_INVITE_BASE_URL", "/friends/invite")

	// WS настройки.
	cfg.WS.MaxMessageBytes = getIntEnv("CHAT_WS_MAX_MESSAGE_BYTES", 64*1024)
	cfg.WS.RateLimitPerSec = getIntEnv("CHAT_WS_RATE_LIMIT", 10)
	cfg.WS.SafeModeRefreshInterval = getDurationEnv("CHAT_WS_SAFE_MODE_REFRESH_INTERVAL", 3*time.Second)
	cfg.Attachments.StorageDir = getEnv("CHAT_ATTACHMENTS_STORAGE_DIR", "/tmp/flexikanban-chat-attachments")
	cfg.Attachments.MaxFilesPerMessage = getIntEnv("CHAT_ATTACHMENTS_MAX_FILES", 4)
	cfg.Attachments.MaxFileSizeBytes = getInt64Env("CHAT_ATTACHMENTS_MAX_FILE_SIZE_BYTES", 8<<20)
	cfg.Attachments.MaxTotalSizeBytes = getInt64Env("CHAT_ATTACHMENTS_MAX_TOTAL_SIZE_BYTES", 20<<20)
	cfg.Attachments.MaxRequestBytes = getInt64Env("CHAT_ATTACHMENTS_MAX_REQUEST_BYTES", cfg.Attachments.MaxTotalSizeBytes+(2<<20))
	cfg.Attachments.Retention = getDurationEnv("CHAT_ATTACHMENTS_RETENTION", 7*24*time.Hour)
	cfg.Attachments.MaxStorageBytes = getInt64Env("CHAT_ATTACHMENTS_MAX_STORAGE_BYTES", 4<<30)
	cfg.Attachments.PruneInterval = getDurationEnv("CHAT_ATTACHMENTS_PRUNE_INTERVAL", 15*time.Minute)

	// Настройки сервиса проектов.
	cfg.ProjectService.BaseURL = strings.TrimRight(getEnv("CHAT_PROJECT_SERVICE_BASE_URL", deriveBaseURL(getEnv("CHAT_PROJECT_VALIDATE_URL", ""))), "/")
	cfg.ProjectService.ValidateURL = getEnv("CHAT_PROJECT_VALIDATE_URL", "")
	cfg.ProjectService.InternalToken = getEnv("CHAT_PROJECT_INTERNAL_TOKEN", "")
	cfg.ProjectService.Timeout = getDurationEnv("CHAT_PROJECT_VALIDATE_TIMEOUT", 2*time.Second)
	cfg.UserService.BaseURL = strings.TrimRight(getEnv("CHAT_USER_SERVICE_BASE_URL", "http://user-service:8080"), "/")

	// Внутренний токен.
	cfg.Internal.Token = getEnv("CHAT_INTERNAL_TOKEN", "")

	// gRPC настройки.
	cfg.GRPC.Address = getEnv("CHAT_GRPC_ADDR", ":9095")
	cfg.GRPC.EnableReflection = getBoolEnv("CHAT_GRPC_ENABLE_REFLECTION", true)
	cfg.GRPC.EnableUI = getBoolEnv("CHAT_GRPC_UI_ENABLED", true)
	cfg.GRPC.UIAddress = getEnv("CHAT_GRPC_UI_ADDR", ":8090")

	// Настройки Cassandra.
	cfg.Cassandra = cassandra.Config{
		Hosts:                    splitAndTrim(getEnv("CHAT_CASSANDRA_HOSTS", "127.0.0.1")),
		Port:                     getIntEnv("CHAT_CASSANDRA_PORT", 9042),
		Username:                 getEnv("CHAT_CASSANDRA_USERNAME", ""),
		Password:                 getEnv("CHAT_CASSANDRA_PASSWORD", ""),
		Keyspace:                 getEnv("CHAT_CASSANDRA_KEYSPACE", "flexikanban_chat"),
		LocalDC:                  getEnv("CHAT_CASSANDRA_LOCAL_DC", ""),
		Consistency:              getEnv("CHAT_CASSANDRA_CONSISTENCY", ""),
		ReplicationFactor:        getIntEnv("CHAT_CASSANDRA_REPLICATION_FACTOR", 1),
		ProtoVersion:             getIntEnv("CHAT_CASSANDRA_PROTO_VERSION", 0),
		ConnectTimeout:           getDurationEnv("CHAT_CASSANDRA_CONNECT_TIMEOUT", 10*time.Second),
		SocketKeepalive:          getDurationEnv("CHAT_CASSANDRA_KEEPALIVE", time.Minute),
		DisableInitialHostLookup: getBoolEnv("CHAT_CASSANDRA_DISABLE_HOST_LOOKUP", false),
	}

	// Настройки Kafka.
	kafkaTimeout := getDurationEnv("CHAT_KAFKA_BATCH_TIMEOUT", 10*time.Millisecond)
	cfg.Kafka = kafka.Config{
		Brokers:      splitAndTrim(getEnv("CHAT_KAFKA_BROKERS", "kafka:9092")),
		Topic:        getEnv("CHAT_KAFKA_TOPIC", "chat-events"),
		BatchSize:    getIntEnv("CHAT_KAFKA_BATCH_SIZE", 1),
		BatchTimeout: kafkaTimeout,
		BatchBytes:   int64(getIntEnv("CHAT_KAFKA_BATCH_BYTES", 1048576)),
		AsyncWorkers: getIntEnv("CHAT_KAFKA_WORKERS", 1),
		MaxAttempts:  getIntEnv("CHAT_KAFKA_MAX_ATTEMPTS", 10),
		WriteTimeout: getDurationEnv("CHAT_KAFKA_WRITE_TIMEOUT", 10*time.Second),
		ReadTimeout:  getDurationEnv("CHAT_KAFKA_READ_TIMEOUT", 10*time.Second),
	}
	cfg.Kafka.RequiredAcks = kafkaRequiredAcks(getEnv("CHAT_KAFKA_REQUIRED_ACKS", "all"))

	// Настройки moderation pipeline.
	cfg.Moderation.Enabled = getBoolEnv("CHAT_MODERATION_ENABLED", true)
	cfg.Moderation.Brokers = splitAndTrim(getEnv("CHAT_MODERATION_BROKERS", "kafka-moderation:9092"))
	cfg.Moderation.JobsTopic = getEnv("CHAT_MODERATION_JOBS_TOPIC", "moderation-chat-jobs")
	cfg.Moderation.ResultsTopic = getEnv("CHAT_MODERATION_RESULTS_TOPIC", "moderation-chat-results")
	cfg.Moderation.ResultsGroupID = getEnv("CHAT_MODERATION_RESULTS_GROUP_ID", "chat-service-moderation-results")
	cfg.Moderation.SourceService = getEnv("CHAT_MODERATION_SOURCE_SERVICE", "chat-service")
	cfg.Moderation.WaitTimeout = getDurationEnv("CHAT_MODERATION_SAFE_WAIT_TIMEOUT", 3*time.Second)
	cfg.Moderation.PollInterval = getDurationEnv("CHAT_MODERATION_SAFE_POLL_INTERVAL", 300*time.Millisecond)

	// Настройки схемы.
	cfg.Schema.AutoMigrate = getBoolEnv("CHAT_SCHEMA_AUTO_MIGRATE", false)
	cfg.Schema.MigrateRetries = getIntEnv("CHAT_SCHEMA_MIGRATE_RETRIES", 60)
	cfg.Schema.MigrateRetryDelay = getDurationEnv("CHAT_SCHEMA_MIGRATE_RETRY_DELAY", 5*time.Second)

	// Проверки заполненности.
	if len(cfg.Cassandra.Hosts) == 0 {
		return cfg, fmt.Errorf("at least one Cassandra host is required")
	}
	if cfg.Cassandra.Keyspace == "" {
		return cfg, fmt.Errorf("cassandra keyspace must be set")
	}
	if len(cfg.Kafka.Brokers) == 0 {
		return cfg, fmt.Errorf("kafka brokers must be set")
	}
	if cfg.Kafka.Topic == "" {
		return cfg, fmt.Errorf("kafka topic must be set")
	}
	if cfg.Moderation.Enabled {
		if len(cfg.Moderation.Brokers) == 0 {
			return cfg, fmt.Errorf("moderation brokers must be set")
		}
		if cfg.Moderation.JobsTopic == "" || cfg.Moderation.ResultsTopic == "" {
			return cfg, fmt.Errorf("moderation topics must be set")
		}
		if cfg.Moderation.WaitTimeout <= 0 {
			cfg.Moderation.WaitTimeout = 3 * time.Second
		}
		if cfg.Moderation.PollInterval <= 0 {
			cfg.Moderation.PollInterval = 300 * time.Millisecond
		}
	}
	if cfg.ProjectService.ValidateURL == "" {
		return cfg, fmt.Errorf("CHAT_PROJECT_VALIDATE_URL must be set")
	}
	if cfg.ProjectService.InternalToken == "" {
		return cfg, fmt.Errorf("CHAT_PROJECT_INTERNAL_TOKEN must be set")
	}
	if cfg.Internal.Token == "" {
		return cfg, fmt.Errorf("CHAT_INTERNAL_TOKEN must be set")
	}
	if cfg.Attachments.MaxFilesPerMessage <= 0 {
		cfg.Attachments.MaxFilesPerMessage = 1
	}
	if cfg.Attachments.MaxFileSizeBytes <= 0 {
		cfg.Attachments.MaxFileSizeBytes = 8 << 20
	}
	if cfg.Attachments.MaxTotalSizeBytes < cfg.Attachments.MaxFileSizeBytes {
		cfg.Attachments.MaxTotalSizeBytes = cfg.Attachments.MaxFileSizeBytes
	}
	if cfg.Attachments.MaxRequestBytes < cfg.Attachments.MaxTotalSizeBytes {
		cfg.Attachments.MaxRequestBytes = cfg.Attachments.MaxTotalSizeBytes + (2 << 20)
	}
	if cfg.Attachments.Retention <= 0 {
		cfg.Attachments.Retention = 7 * 24 * time.Hour
	}
	if cfg.Attachments.MaxStorageBytes <= 0 {
		cfg.Attachments.MaxStorageBytes = 4 << 30
	}
	if cfg.Attachments.MaxStorageBytes < cfg.Attachments.MaxFileSizeBytes {
		cfg.Attachments.MaxStorageBytes = cfg.Attachments.MaxFileSizeBytes
	}
	if cfg.Attachments.PruneInterval <= 0 {
		cfg.Attachments.PruneInterval = 15 * time.Minute
	}

	return cfg, nil
}

// kafkaRequiredAcks - преобразует строку в RequiredAcks.
func kafkaRequiredAcks(val string) kafkago.RequiredAcks {
	switch strings.ToLower(val) {
	case "none":
		return kafkago.RequireNone
	case "all":
		return kafkago.RequireAll
	default:
		return kafkago.RequireOne
	}
}

// getEnv - чтение переменной окружения со значением по умолчанию.
func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}

// getIntEnv - чтение целочисленной переменной окружения.
func getIntEnv(key string, fallback int) int {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		if parsed, err := strconv.Atoi(val); err == nil {
			return parsed
		}
	}
	return fallback
}

// getInt64Env - чтение целочисленной переменной окружения.
func getInt64Env(key string, fallback int64) int64 {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		if parsed, err := strconv.ParseInt(val, 10, 64); err == nil {
			return parsed
		}
	}
	return fallback
}

// getBoolEnv - чтение булевой переменной окружения.
func getBoolEnv(key string, fallback bool) bool {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		if parsed, err := strconv.ParseBool(val); err == nil {
			return parsed
		}
	}
	return fallback
}

// getDurationEnv - чтение переменной окружения с длительностью.
func getDurationEnv(key string, fallback time.Duration) time.Duration {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		if parsed, err := time.ParseDuration(val); err == nil {
			return parsed
		}
	}
	return fallback
}

// splitAndTrim - разбивает строку по запятым и обрезает пробелы.
func splitAndTrim(val string) []string {
	if val == "" {
		return nil
	}
	parts := strings.Split(val, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func deriveBaseURL(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed == nil || parsed.Scheme == "" || parsed.Host == "" {
		return ""
	}
	return strings.TrimRight(parsed.Scheme+"://"+parsed.Host, "/")
}
