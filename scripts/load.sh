#!/usr/bin/env bash
set -euo pipefail
mkdir -p docs/results
RATE=${1:-500}; DURATION=${2:-5m}; LABEL=${3:-local}; BASE=${BASE:-http://localhost:8080}
USERS=$((RATE/10)); if [ "$USERS" -lt 1 ]; then USERS=1; fi
.venv/bin/locust -f tests/locustfile.py --headless -H "$BASE" -u "$USERS" -r 25 -t "$DURATION" --csv "docs/results/${LABEL}-${RATE}" --html "docs/results/${LABEL}-${RATE}.html" 2>&1 | tee "docs/results/${LABEL}-${RATE}.log"
