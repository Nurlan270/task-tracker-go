package kafka

type Config struct {
	Brokers []string `env:"KAFKA_BROKERS" env-default:"kafka-1:9092" env-separator:"," yaml:"brokers"`
	Topics  []string `env:"KAFKA_TOPICS"                             env-separator:"," yaml:"topics"`
}
