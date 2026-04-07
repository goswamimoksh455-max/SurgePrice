#!/bin/bash
# FILE: scripts/create-topics.sh
set -e

KAFKA_BROKER="kafka-1:9092"

echo "📦 Creating Kafka topics..."

TOPICS=(
  "ride-requests:12"
  "driver-locations:12"
  "driver-status:6"
  "ride-completions:6"
  "rider-context:6"
  "rider-sessions:6"
  "weather-updates:3"
  "weather-alerts:3"
  "event-updates:3"
  "surge-updates:6"
  "dead-letter-queue:3"
)

for TOPIC_SPEC in "${TOPICS[@]}"; do
  TOPIC="${TOPIC_SPEC%%:*}"
  PARTITIONS="${TOPIC_SPEC##*:}"
  echo "  Creating $TOPIC ($PARTITIONS partitions)..."
  docker exec atlas-kafka-1 kafka-topics --create \
    --bootstrap-server $KAFKA_BROKER \
    --topic "$TOPIC" \
    --partitions "$PARTITIONS" \
    --replication-factor 1 \
    --if-not-exists 2>/dev/null || true
done

echo ""
echo "✅ All topics created. Listing:"
docker exec atlas-kafka-1 kafka-topics --list --bootstrap-server $KAFKA_BROKER
