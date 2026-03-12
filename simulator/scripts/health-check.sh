#!/usr/bin/env bash
# Verify all simulator services are running and healthy.
set -euo pipefail

echo "Checking simulator services..."

PASS=0
FAIL=0

check_service() {
  local name=$1
  local check_cmd=$2
  if eval "$check_cmd" > /dev/null 2>&1; then
    echo "  [OK] $name"
    PASS=$((PASS + 1))
  else
    echo "  [FAIL] $name"
    FAIL=$((FAIL + 1))
  fi
}

# Check MQTT broker
check_service "MQTT Broker (1883)" "nc -z localhost 1883"

# Check RTSP camera
check_service "RTSP Camera (8554)" "nc -z localhost 8554"

# Check Docker services
if command -v docker &> /dev/null; then
  RUNNING=$(docker compose -f "$(dirname "$0")/../docker-compose.yml" ps --status running -q 2>/dev/null | wc -l)
  check_service "Docker services ($RUNNING running)" "[ $RUNNING -gt 0 ]"
fi

echo ""
echo "Results: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ] && exit 0 || exit 1
