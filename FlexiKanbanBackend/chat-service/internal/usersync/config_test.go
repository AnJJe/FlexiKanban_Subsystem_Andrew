package usersync

import "testing"

func TestLoadConfigPrefersChatSpecificEnvironment(t *testing.T) {
	t.Setenv("CHAT_USER_SYNC_BOOTSTRAP_SERVERS", "chat-kafka-1:9092, chat-kafka-2:9092")
	t.Setenv("KAFKA_USER_SYNC_BOOTSTRAP_SERVERS", "shared-kafka:9092")
	t.Setenv("CHAT_USER_SYNC_TOPIC", "chat-user-sync")
	t.Setenv("KAFKA_USER_SYNC_TOPIC", "shared-user-sync")
	t.Setenv("CHAT_USER_SYNC_ACK_TOPIC", "chat-user-sync-ack")
	t.Setenv("KAFKA_USER_SYNC_ACK_TOPIC", "shared-user-sync-ack")
	t.Setenv("CHAT_USER_SYNC_GROUP_ID", "chat-service-sync")

	cfg := LoadConfig()

	if len(cfg.Brokers) != 2 || cfg.Brokers[0] != "chat-kafka-1:9092" || cfg.Brokers[1] != "chat-kafka-2:9092" {
		t.Fatalf("unexpected brokers: %#v", cfg.Brokers)
	}
	if cfg.Topic != "chat-user-sync" {
		t.Fatalf("unexpected topic: %s", cfg.Topic)
	}
	if cfg.AckTopic != "chat-user-sync-ack" {
		t.Fatalf("unexpected ack topic: %s", cfg.AckTopic)
	}
	if cfg.GroupID != "chat-service-sync" {
		t.Fatalf("unexpected group id: %s", cfg.GroupID)
	}
}
