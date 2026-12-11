#!/usr/bin/env bash

set -eu

KAFKA_TOPICS="/opt/kafka/bin/kafka-topics.sh"

echo "Waiting for Kafka cluster..."

until $KAFKA_TOPICS \
    --bootstrap-server "$BOOTSTRAP_SERVERS" \
    --list >/dev/null 2>&1
do
    sleep 2
done

echo "Kafka cluster is ready."

create_topic() {
    local name=$1

    echo "Creating topic: $name"

    $KAFKA_TOPICS \
        --bootstrap-server "$BOOTSTRAP_SERVERS" \
        --create \
        --if-not-exists \
        --topic "$name"
}

# Create listed topics
for t in $TOPICS ; do
  create_topic "$t"
done

echo "Kafka initialization completed successfully."