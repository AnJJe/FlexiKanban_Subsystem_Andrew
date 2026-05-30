package usersync

import (
	"os"
	"strings"
)

// Config describes how to connect to Kafka for user synchronization.
type Config struct {
	Brokers  []string
	Topic    string
	AckTopic string
	GroupID  string
}

// LoadConfig fills Config from environment variables using sensible defaults.
func LoadConfig() Config {
	brokers := strings.TrimSpace(os.Getenv("CHAT_USER_SYNC_BOOTSTRAP_SERVERS"))
	if brokers == "" {
		brokers = strings.TrimSpace(os.Getenv("KAFKA_USER_SYNC_BOOTSTRAP_SERVERS"))
	}
	if brokers == "" {
		brokers = strings.TrimSpace(os.Getenv("KAFKA_BOOTSTRAP_SERVERS_USER_SYNC"))
	}
	if brokers == "" {
		brokers = "kafka-sync:9092"
	}

	return Config{
		Brokers:  splitAndTrim(brokers),
		Topic:    firstNonEmpty(os.Getenv("CHAT_USER_SYNC_TOPIC"), os.Getenv("KAFKA_USER_SYNC_TOPIC"), "user-sync-topic"),
		AckTopic: firstNonEmpty(os.Getenv("CHAT_USER_SYNC_ACK_TOPIC"), os.Getenv("KAFKA_USER_SYNC_ACK_TOPIC"), "user-sync-acks"),
		GroupID:  firstNonEmpty(os.Getenv("CHAT_USER_SYNC_GROUP_ID"), "chat-service-user-sync"),
	}
}

func splitAndTrim(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			return trimmed
		}
	}
	return ""
}
