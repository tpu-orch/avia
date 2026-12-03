package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadRejectsIncompleteKafkaConfig(t *testing.T) {
	t.Setenv("KAFKA_BROKER", "kafka:29092")
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("kafka:\n  reserve_topic: ticket.reserve\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "kafka topics and group_id") {
		t.Fatalf("Load() error = %v, want incomplete Kafka config error", err)
	}
}
