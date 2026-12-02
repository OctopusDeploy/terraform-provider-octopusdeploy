#!/bin/bash

# Fail on new client.<Service>.GetByID(id) / DeleteByID(id) calls. They use the provider's space, not the resource's
# space_id; use the package helpers that take a space ID instead, e.g. projects.GetByID(client, spaceID, id).
# Existing call sites are listed in space_bound_client_calls_allowlist.txt.

set -euo pipefail

cd "$(dirname "$0")/../.."

allowlist="ci-scripts/helpers/space_bound_client_calls_allowlist.txt"
pattern='\b[Cc]lient\.[A-Z][A-Za-z]+\.(GetByID|DeleteByID)\('

current=$(grep -rnoE "$pattern" --include='*.go' octopusdeploy octopusdeploy_framework \
  | grep -v '_test\.go:' \
  | sed -E 's/^([^:]+):[0-9]+:.*[Cc]lient\.([A-Za-z]+)\.([A-Za-z]+)\($/\1 \2.\3/' \
  | sort | uniq -c | awk '{print $1, $2, $3}' || true)

allowed=$(grep -vE '^\s*(#|$)' "$allowlist" | awk '{print $1, $2, $3}' | sort -k2 || true)

failed=0
while read -r count file call; do
  [ -z "$file" ] && continue
  allowed_count=$(echo "$allowed" | awk -v f="$file" -v c="$call" '$2 == f && $3 == c {print $1}')
  allowed_count=${allowed_count:-0}
  if [ "$count" -gt "$allowed_count" ]; then
    echo "::error file=$file::$file calls client.$call $count time(s), $allowed_count allowed. Use the package level helper that takes a space ID instead."
    failed=1
  fi
done <<< "$current"

while read -r count file call; do
  [ -z "$file" ] && continue
  current_count=$(echo "$current" | awk -v f="$file" -v c="$call" '$2 == f && $3 == c {print $1}')
  current_count=${current_count:-0}
  if [ "$current_count" -lt "$count" ]; then
    echo "::notice::$file now calls client.$call $current_count time(s). Lower its entry in $allowlist to $current_count, or remove it if 0."
  fi
done <<< "$allowed"

if [ "$failed" -ne 0 ]; then
  exit 1
fi

echo "::notice::No new space-bound client calls found."
