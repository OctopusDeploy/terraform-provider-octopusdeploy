#!/usr/bin/env bash

# Wait for the acceptance test Gitea server, then create its admin user and the repositories tests use.
# Safe to run more than once. Tests read the same defaults (see gitea_test.go).

set -euo pipefail

compose_file="$(dirname "$0")/docker-compose.yml"
url="${GITEA_URL:-http://localhost:${GITEATESTPORT:-13000}}"
username="${GITEA_USERNAME:-octopus}"
password="${GITEA_PASSWORD:-Password01!}"
timeout="${GITEASTARTUPTIMEOUT:-300}"
repositories="${GITEA_REPOSITORIES:-platform-hub}"

echo "Waiting for Gitea at $url (up to ${timeout}s)..."
deadline=$((SECONDS + timeout))
until curl -sf -o /dev/null "$url/api/healthz"; do
  if ((SECONDS >= deadline)); then
    echo "Gitea at $url did not become healthy within ${timeout}s" >&2
    exit 1
  fi
  sleep 2
done

if curl -sf -o /dev/null -u "$username:$password" "$url/api/v1/user"; then
  echo "Gitea user $username already exists."
else
  docker compose -f "$compose_file" exec -T -u git gitea \
    gitea admin user create --admin --username "$username" --password "$password" \
    --email "$username@example.com" --must-change-password=false
  echo "Created Gitea user $username."
fi

for repository in $repositories; do
  status=$(curl -s -o /dev/null -w '%{http_code}' -u "$username:$password" "$url/api/v1/repos/$username/$repository")
  if [[ "$status" == "200" ]]; then
    echo "Gitea repository $username/$repository already exists."
    continue
  fi
  # auto_init gives the repository a first commit on main, which Octopus needs to read and write it.
  curl -sf -o /dev/null -u "$username:$password" -H "Content-Type: application/json" \
    --data "{\"name\": \"$repository\", \"auto_init\": true, \"default_branch\": \"main\", \"private\": true}" \
    "$url/api/v1/user/repos"
  echo "Created Gitea repository $username/$repository."
done
