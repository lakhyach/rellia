#!/bin/sh
set -eu

: "${FATHOM_KAFKA_HOST:?Render must provide the private Kafka hostname}"
export KAFKA_CONTROLLER_QUORUM_VOTERS="1@${FATHOM_KAFKA_HOST}:9093"
export KAFKA_ADVERTISED_LISTENERS="INTERNAL://${FATHOM_KAFKA_HOST}:9092"

exec /etc/kafka/docker/run
