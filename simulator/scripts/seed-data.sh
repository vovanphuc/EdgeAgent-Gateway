#!/usr/bin/env bash
# Pre-populate MQTT topics with sample data for development/testing.
set -euo pipefail

BROKER="${BROKER:-localhost}"
PORT="${PORT:-1883}"

echo "Seeding MQTT topics at ${BROKER}:${PORT}..."

# Requires mosquitto_pub (apt install mosquitto-clients)
for i in $(seq 1 5); do
  TEMP=$(echo "scale=2; 20 + $RANDOM % 1000 / 100" | bc)
  HUMID=$(echo "scale=2; 40 + $RANDOM % 4000 / 100" | bc)
  TS=$(date -u +"%Y-%m-%dT%H:%M:%SZ")

  mosquitto_pub -h "$BROKER" -p "$PORT" -t "sensors/temp-01/data" -m \
    "{\"device_id\":\"sim-mqtt-temp-01\",\"metric\":\"temperature\",\"value\":${TEMP},\"unit\":\"°C\",\"timestamp\":\"${TS}\"}"

  mosquitto_pub -h "$BROKER" -p "$PORT" -t "sensors/humid-01/data" -m \
    "{\"device_id\":\"sim-mqtt-humid-01\",\"metric\":\"humidity\",\"value\":${HUMID},\"unit\":\"%\",\"timestamp\":\"${TS}\"}"

  echo "  Published reading $i: temp=${TEMP}°C, humid=${HUMID}%"
  sleep 0.5
done

echo "Seed data complete."
