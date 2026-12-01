#!/bin/bash

# For each type removed from octopusdeploy/provider.go since the merge base, require a *_migration_test.go that uses
# it, applies a released provider, calls useRegistryProviders(t) and asserts an empty plan. Resources also need an
# import test. Types removed on purpose are listed in removed_sdk_types.txt.
#
# Usage: check_migration_tests.sh [base_ref]   (default: origin/main)

set -euo pipefail

cd "$(dirname "$0")/../.."

BASE_REF=${1:-origin/main}
PROVIDER_FILE="octopusdeploy/provider.go"
TEST_DIR="octopusdeploy_framework"
REMOVED_LIST="ci-scripts/helpers/removed_sdk_types.txt"

base_commit=$(git merge-base "$BASE_REF" HEAD)
echo "Checking for migrated SDKv2 types between $base_commit ($BASE_REF) and the working tree"

# Print the keys of one map (DataSourcesMap or ResourcesMap) in provider.go source read from stdin.
map_keys() {
  awk -v map="$1" '
    $0 ~ map":" { inside = 1; next }
    inside && /^[[:space:]]*}/ { inside = 0 }
    inside && match($0, /"octopusdeploy_[a-z0-9_]+"/) { print substr($0, RSTART + 1, RLENGTH - 2) }
  ' | sort -u
}

base_source=$(git show "$base_commit:$PROVIDER_FILE" 2>/dev/null || true)
current_source=$(cat "$PROVIDER_FILE" 2>/dev/null || true)

removed() {
  comm -23 <(echo "$base_source" | map_keys "$1") <(echo "$current_source" | map_keys "$1")
}

# Print test files that contain the given fixed string. HCL in Go strings may escape the quotes, so callers pass a
# pattern that allows an optional backslash before each quote.
files_matching() {
  grep -lE "$2" $1 2>/dev/null || true
}

failed=0
fail() {
  echo "::error::$1"
  failed=1
}

check_migration_test() {
  local kind=$1 type=$2
  local pattern="${kind} \\\\?\"${type}\\\\?\""
  local candidates
  candidates=$(files_matching "$TEST_DIR/*_migration_test.go" "$pattern")

  if [ -z "$candidates" ]; then
    fail "$kind $type was removed from the SDK provider but no $TEST_DIR/*_migration_test.go contains $kind \"$type\"."
    return
  fi

  local file
  for file in $candidates; do
    if grep -qE 'ExternalProviders|releasedProvider\(' "$file" &&
      grep -q 'useRegistryProviders(t)' "$file" &&
      grep -q 'ExpectEmptyPlan' "$file"; then
      echo "  $kind $type: migration test $file"
      return
    fi
  done

  fail "$kind $type: migration tests found ($(echo $candidates)) but none applies a released provider, calls useRegistryProviders(t) and asserts plancheck.ExpectEmptyPlan()."
}

check_import_test() {
  local type=$1
  local pattern="resource \\\\?\"${type}\\\\?\""
  local file
  for file in $(files_matching "$TEST_DIR/*_test.go" "$pattern"); do
    if grep -q 'ImportState' "$file"; then
      echo "  resource $type: import test $file"
      return
    fi
  done

  fail "resource $type: no $TEST_DIR/*_test.go that contains resource \"$type\" tests import (ImportState)."
}

removed_resources=$(removed ResourcesMap)
removed_data_sources=$(removed DataSourcesMap)

if [ -z "$removed_resources" ] && [ -z "$removed_data_sources" ]; then
  echo "::notice::No SDKv2 resources or data sources were migrated."
  exit 0
fi

is_deliberately_removed() {
  grep -qxE "[[:space:]]*$1[[:space:]]+$2[[:space:]]*" "$REMOVED_LIST" 2>/dev/null
}

for type in $removed_resources; do
  if is_deliberately_removed resource "$type"; then
    echo "  resource $type: listed in $REMOVED_LIST, skipped"
    continue
  fi
  check_migration_test resource "$type"
  check_import_test "$type"
done

for type in $removed_data_sources; do
  if is_deliberately_removed data "$type"; then
    echo "  data $type: listed in $REMOVED_LIST, skipped"
    continue
  fi
  check_migration_test data "$type"
done

if [ "$failed" -ne 0 ]; then
  echo "See migration-readme.md for the migration recipe."
  exit 1
fi

echo "::notice::Migration test requirements satisfied."
