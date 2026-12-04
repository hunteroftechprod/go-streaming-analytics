#!/usr/bin/env bash
set -euo pipefail
BASE=${BASE:-http://localhost:8080}
curl -fsS "$BASE/health"; curl -fsS "$BASE/ready"
for i in $(seq 1 50); do
  curl -fsS -X POST "$BASE/ingest" -H 'Content-Type: application/json' -d "{\"device_id\":\"cache-test\",\"timestamp\":\"$(date -u +%FT%TZ)\",\"cpu\":40,\"rps\":500}" >/dev/null
done
curl -fsS -X POST "$BASE/ingest" -H 'Content-Type: application/json' -d "{\"device_id\":\"cache-test\",\"timestamp\":\"$(date -u +%FT%TZ)\",\"cpu\":90,\"rps\":1000}"; echo
curl -fsS "$BASE/analyze?device_id=cache-test&cache=1"; echo
curl -fsS "$BASE/analyze?device_id=cache-test&cache=0"; echo
curl -fsS "$BASE/metrics" | grep '^stream_'
