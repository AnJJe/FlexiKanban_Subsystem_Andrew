package chatsync

import (
	"os"
	"strconv"
	"strings"
)

// Config describes how to connect to Kafka for chat synchronization.
type Config struct {
	Brokers           string
	Topic             string
	GroupID           string
	RecentMessagesCap int
	ExternalDBType    string
	ShardID           string
}

// LoadConfig fills Config from environment variables using sensible defaults.
func LoadConfig() Config {
	brokers := firstNonEmpty(
		os.Getenv("KAFKA_CHAT_BOOTSTRAP_SERVERS"),
		os.Getenv("KAFKA_BOOTSTRAP_SERVERS_CHAT"),
		os.Getenv("KAFKA_BOOTSTRAP_SERVERS"),
	)
	if brokers == "" {
		brokers = "localhost:9092"
	}

	cap := 20
	if raw := strings.TrimSpace(os.Getenv("KAFKA_CHAT_RECENT_LIMIT")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			cap = parsed
		}
	}
	if cap <= 0 {
		cap = 20
	}

	return Config{
		Brokers:           brokers,
		Topic:             firstNonEmpty(os.Getenv("KAFKA_CHAT_TOPIC"), "chat-events"),
		GroupID:           firstNonEmpty(os.Getenv("KAFKA_CHAT_GROUP_ID"), "project-service-chat-sync"),
		RecentMessagesCap: cap,
		ExternalDBType:    firstNonEmpty(os.Getenv("KAFKA_CHAT_EXTERNAL_DB_TYPE"), "cassandra"),
		ShardID:           firstNonEmpty(os.Getenv("KAFKA_CHAT_SHARD_ID"), "default"),
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
