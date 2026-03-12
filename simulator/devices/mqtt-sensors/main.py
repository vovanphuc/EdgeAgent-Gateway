#!/usr/bin/env python3
"""Virtual MQTT sensor simulator.

Publishes fake telemetry data to an MQTT broker at regular intervals.
Configured via environment variables:
  BROKER      — MQTT broker URL (default: tcp://localhost:1883)
  SENSORS     — Comma-separated sensor definitions: name:type:min:max
  INTERVAL_MS — Publish interval in milliseconds (default: 3000)
"""

import json
import os
import random
import sys
import time

try:
    import paho.mqtt.client as mqtt
except ImportError:
    print("paho-mqtt not installed, running in dry-run mode", file=sys.stderr)
    mqtt = None


UNITS = {
    "temperature": "°C",
    "humidity": "%",
    "pressure": "hPa",
    "light": "lux",
    "co2": "ppm",
}


def parse_sensors(spec: str) -> list[dict]:
    """Parse sensor spec like 'temp-01:temperature:20:30,humid-01:humidity:40:80'."""
    sensors = []
    if not spec:
        return sensors
    for entry in spec.split(","):
        parts = entry.strip().split(":")
        if len(parts) != 4:
            print(f"Skipping invalid sensor spec: {entry}", file=sys.stderr)
            continue
        sensors.append({
            "name": parts[0],
            "type": parts[1],
            "min": float(parts[2]),
            "max": float(parts[3]),
        })
    return sensors


def main():
    broker_url = os.environ.get("BROKER", "tcp://localhost:1883")
    sensors = parse_sensors(os.environ.get("SENSORS", "temp-01:temperature:20:30"))
    interval = int(os.environ.get("INTERVAL_MS", "3000")) / 1000.0

    if not sensors:
        print("No sensors configured", file=sys.stderr)
        sys.exit(1)

    print(f"Simulator starting: {len(sensors)} sensors, interval={interval}s", file=sys.stderr)
    for s in sensors:
        print(f"  Sensor: {s['name']} ({s['type']}) range=[{s['min']}, {s['max']}]", file=sys.stderr)

    # Parse broker host and port
    host = broker_url.replace("tcp://", "").split(":")[0]
    port = int(broker_url.split(":")[-1])

    client = None
    if mqtt:
        client = mqtt.Client(client_id="sim-sensors")
        # Retry connection
        for attempt in range(10):
            try:
                client.connect(host, port)
                client.loop_start()
                print(f"Connected to MQTT broker at {host}:{port}", file=sys.stderr)
                break
            except Exception as e:
                print(f"Connection attempt {attempt + 1} failed: {e}", file=sys.stderr)
                time.sleep(2)
        else:
            print("Failed to connect to MQTT broker after 10 attempts", file=sys.stderr)
            sys.exit(1)

    try:
        while True:
            for sensor in sensors:
                value = round(random.uniform(sensor["min"], sensor["max"]), 2)
                payload = json.dumps({
                    "device_id": f"sim-mqtt-{sensor['name']}",
                    "metric": sensor["type"],
                    "value": value,
                    "unit": UNITS.get(sensor["type"], ""),
                    "timestamp": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
                })

                topic = f"sensors/{sensor['name']}/data"
                if client:
                    client.publish(topic, payload, qos=1)
                print(f"Published {topic}: {payload}", file=sys.stderr)

            time.sleep(interval)
    except KeyboardInterrupt:
        print("Shutting down sensor simulator", file=sys.stderr)
    finally:
        if client:
            client.loop_stop()
            client.disconnect()


if __name__ == "__main__":
    main()
