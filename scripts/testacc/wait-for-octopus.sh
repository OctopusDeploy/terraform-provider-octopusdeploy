#!/usr/bin/env bash

# Wait for the acceptance test Octopus Server to become healthy, then disable its built-in rate limiting policies
# (container-bootstrap ignores DISABLE_RATE_LIMITING).

set -euo pipefail

url="${OCTOPUS_URL:-http://localhost:${OCTOTESTPORT:-18080}}"
api_key="${OCTOPUS_APIKEY:-API-ABCDEFGHIJKLMNOPQURTUVWXYZ12345}"
timeout="${OCTOTESTSTARTUPTIMEOUT:-900}"

echo "Waiting for Octopus Server at $url (up to ${timeout}s)..."
deadline=$((SECONDS + timeout))
until curl -sf -o /dev/null "$url/api/serverstatus/health"; do
  if ((SECONDS >= deadline)); then
    echo "Octopus Server at $url did not become healthy within ${timeout}s" >&2
    exit 1
  fi
  sleep 2
done
echo "Octopus Server is healthy after ${SECONDS}s."

policies_url="$url/api/ratelimitingpolicies"
status=$(curl -s -o /dev/null -w '%{http_code}' -H "X-Octopus-ApiKey: $api_key" "$policies_url")
if [[ "$status" == "404" ]]; then
  echo "This server version has no rate limiting policies; nothing to disable."
  exit 0
fi

enabled_ids=$(curl -sf -H "X-Octopus-ApiKey: $api_key" "$policies_url?take=100" |
  python3 -c 'import json, sys; print(" ".join(p["Id"] for p in json.load(sys.stdin)["Items"] if p.get("IsEnabled")))')

for id in $enabled_ids; do
  curl -sf -H "X-Octopus-ApiKey: $api_key" "$policies_url/$id" |
    python3 -c 'import json, sys; p = json.load(sys.stdin); p["IsEnabled"] = False; print(json.dumps(p))' |
    curl -sf -o /dev/null -X PUT -H "X-Octopus-ApiKey: $api_key" -H "Content-Type: application/json" --data @- "$policies_url/$id"
  echo "Disabled rate limiting policy $id."
done
