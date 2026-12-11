package kafka

import "time"

type Config struct {
	Brokers              []string      `env:"KAFKA_BROKERS"             env-default:"localhost:9092" env-separator:"," yaml:"brokers"`
	EventEmitterInterval time.Duration `env:"KAFKA_EVENT_EMIT_INTERVAL" env-default:"15s"                              yaml:"event_emitter_interval"`
}
