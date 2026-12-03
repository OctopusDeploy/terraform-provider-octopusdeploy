#!/usr/bin/env bash

# End-to-end check of the Platform Hub resources against a local Octopus Server and Gitea.
# See README.md in this folder. Needs docker, go, terraform, curl, jq, openssl and LICENSE (a base64 Octopus licence).

set -euo pipefail

usage() {
  cat <<'EOF'
Usage: run.sh [options]

Starts its own Octopus Server and Gitea, builds the provider from this repository, then applies, checks, changes
and destroys the configuration in this folder. Prints a PASS/FAIL line per stage.

Options:
  --keep-stack     Leave the containers running at the end (they are taken down by default).
  --skip-destroy   Stop after stage 4: keep the Terraform state and the containers for a later --destroy-only.
  --destroy-only   Run only stage 5 (destroy and leftover checks) on the state of an earlier --skip-destroy run.
  --down           Take the containers down (docker compose down -v), delete the work folder and exit.
  -h, --help       Show this help.

Environment:
  LICENSE              Base64 encoded Octopus licence (required to start the server).
  OCTOTESTVERSION      Octopus Server image tag (default: latest).
  OCTOTESTIMAGEURL     Octopus Server image (default: docker.packages.octopushq.com/octopusdeploy/octopusdeploy).
  E2E_OCTOPUS_PORT     Host port for Octopus (default: 18090).
  E2E_GITEA_PORT       Host port for Gitea (default: 13090).
  E2E_COMPOSE_PROJECT  Docker Compose project name (default: tfp-e2e).
EOF
}

keep_stack=false
skip_destroy=false
destroy_only=false
down_only=false
stage_function=""
while (($#)); do
  case "$1" in
  __stage)
    # Internal: run_stage runs each stage as a new process, so `set -e` applies inside it.
    stage_function="$2"
    shift
    ;;
  --keep-stack) keep_stack=true ;;
  --skip-destroy) skip_destroy=true keep_stack=true ;;
  --destroy-only) destroy_only=true ;;
  --down) down_only=true ;;
  -h | --help)
    usage
    exit 0
    ;;
  *)
    echo "Unknown option: $1" >&2
    usage >&2
    exit 2
    ;;
  esac
  shift
done

here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$here/../../.." && pwd)"
work="$here/.work"

export COMPOSE_PROJECT_NAME="${E2E_COMPOSE_PROJECT:-tfp-e2e}"
export OCTOTESTPORT="${E2E_OCTOPUS_PORT:-18090}"
export GITEATESTPORT="${E2E_GITEA_PORT:-13090}"
export OCTOTESTVERSION="${OCTOTESTVERSION:-latest}"
octopus_url="http://localhost:$OCTOTESTPORT"
gitea_url="http://localhost:$GITEATESTPORT"
api_key="API-ABCDEFGHIJKLMNOPQURTUVWXYZ12345"
gitea_user="octopus"
gitea_password="Password01!"
gitea_repo="platform-hub"
git_ref="main"
toggles=(project-template-lifecycles project-templates-managed-lifecycles-and-channels retiring-templates-and-policies flexible-project-templates)

if [[ "$COMPOSE_PROJECT_NAME" == "terraform-provider-octopusdeploy-testacc" ]]; then
  echo "Refusing to use the shared acceptance test compose project." >&2
  exit 2
fi

compose() {
  docker compose -p "$COMPOSE_PROJECT_NAME" -f "$repo/scripts/testacc/docker-compose.yml" -f "$here/docker-compose.override.yml" "$@"
}

log() { printf '\n\033[1m%s\033[0m\n' "$*"; }

# --- Octopus and Gitea API helpers ---

api() {
  local method="$1" path="$2" body="${3:-}"
  local args=(-sS --fail-with-body -X "$method" -H "X-Octopus-ApiKey: $api_key")
  if [[ -n "$body" ]]; then
    args+=(-H "Content-Type: application/json" --data "$body")
  fi
  curl "${args[@]}" "$octopus_url$path"
}

api_status() {
  curl -s -o /dev/null -w '%{http_code}' -H "X-Octopus-ApiKey: $api_key" "$octopus_url$1"
}

gitea() {
  curl -sS --fail-with-body -u "$gitea_user:$gitea_password" "$gitea_url/api/v1$1"
}

tf_output() {
  terraform -chdir="$here" output -raw "$1"
}

# --- Stages ---

stage_names=()
stage_results=()
stage_times=()

# Runs a stage function in a new process of this script, so `set -e` applies inside it (bash ignores it in a function
# called from a condition), and records PASS or FAIL with its duration.
run_stage() {
  local name="$1" start=$SECONDS rc=0
  log "=== $name"
  "$0" __stage "$2" || rc=$?
  stage_names+=("$name")
  stage_times+=($((SECONDS - start)))
  if ((rc == 0)); then
    stage_results+=(PASS)
  else
    stage_results+=(FAIL)
  fi
  return $rc
}

print_summary() {
  log "=== Summary"
  local i failed=0
  for i in "${!stage_names[@]}"; do
    printf '%-4s  %4ss  %s\n' "${stage_results[$i]}" "${stage_times[$i]}" "${stage_names[$i]}"
    [[ "${stage_results[$i]}" == PASS ]] || failed=1
  done
  if ((${#stage_names[@]} == 0)); then
    echo "No stage ran."
  elif ((failed)); then
    echo "Result: FAIL"
  else
    echo "Result: PASS"
  fi
}

start_stack() {
  if [[ -z "${LICENSE:-}" ]]; then
    echo "Set LICENSE to a base64 encoded Octopus licence." >&2
    return 1
  fi
  mkdir -p "$work"
  # The master key must stay the same while the database lives, or compose recreates the server with a key that
  # cannot read it.
  [[ -s "$work/master-key" ]] || openssl rand -base64 32 >"$work/master-key"
  OCTOTESTMASTERKEY="$(cat "$work/master-key")" compose up -d
  "$repo/scripts/testacc/wait-for-octopus.sh"
  "$repo/scripts/testacc/setup-gitea.sh"

  local toggles_json missing=0 toggle
  toggles_json="$(api GET /api/configuration/feature-toggles)"
  for toggle in "${toggles[@]}"; do
    if [[ "$(jq -r --arg n "$toggle" '.FeatureToggles[] | select(.Name == $n) | .IsEnabled' <<<"$toggles_json")" == "true" ]]; then
      echo "Feature toggle $toggle is on."
    else
      echo "Feature toggle $toggle is not on." >&2
      missing=1
    fi
  done
  echo "Octopus Server $(api GET /api | jq -r .Version)."

  # container-bootstrap turns the built-in worker off. The steps run on it, in the default worker pool.
  api GET /api/featuresconfiguration | jq '.IsBuiltInWorkerEnabled = true' |
    api PUT /api/featuresconfiguration @- | jq -e '.IsBuiltInWorkerEnabled' >/dev/null
  echo "Built-in worker enabled."
  return $missing
}

build_provider() {
  mkdir -p "$work/bin"
  (cd "$repo" && go build -o "$work/bin/terraform-provider-octopusdeploy" .)
  cat >"$work/terraformrc" <<EOF
provider_installation {
  dev_overrides {
    "octopusdeploy/octopusdeploy" = "$work/bin"
  }
  direct {}
}
EOF
  echo "Built the provider into $work/bin."
}

# A self-signed certificate for the Platform Hub certificate resource.
make_certificate() {
  [[ -s "$work/certificate.pfx" ]] && return 0
  openssl req -x509 -newkey rsa:2048 -nodes -days 30 -subj "/CN=platform-hub-e2e" \
    -keyout "$work/certificate.key" -out "$work/certificate.crt" 2>/dev/null
  openssl pkcs12 -export -inkey "$work/certificate.key" -in "$work/certificate.crt" \
    -out "$work/certificate.pfx" -passout pass:e2e-certificate
}

terraform_env() {
  export TF_CLI_CONFIG_FILE="$work/terraformrc"
  export TF_DATA_DIR="$work/terraform-data"
  export TF_IN_AUTOMATION=1
  [[ -s "$work/run-id" ]] || echo "r$(openssl rand -hex 3)" >"$work/run-id"
  export TF_VAR_run_id="$(cat "$work/run-id")"
  export TF_VAR_octopus_url="$octopus_url"
  export TF_VAR_octopus_api_key="$api_key"
  export TF_VAR_certificate_password="e2e-certificate"
  export TF_VAR_certificate_pfx_base64="$(base64 <"$work/certificate.pfx" | tr -d '\n')"
}

stage_apply() {
  terraform -chdir="$here" init -input=false -no-color >"$work/init.log" || {
    cat "$work/init.log"
    return 1
  }
  terraform -chdir="$here" apply -input=false -auto-approve -no-color
}

# Exit code 2 from a detailed plan means changes.
stage_plan_empty() {
  local rc=0
  terraform -chdir="$here" plan -input=false -detailed-exitcode -no-color >"$work/plan.log" || rc=$?
  if ((rc == 0)); then
    echo "No changes."
    return 0
  fi
  cat "$work/plan.log"
  ((rc == 2)) && echo "The plan is not empty." >&2
  return 1
}

# Waits for a server task and fails unless it succeeded. Saves its log to the work folder.
wait_for_task() {
  local task_id="$1" deadline=$((SECONDS + 600)) task state
  while :; do
    task="$(api GET "/api/tasks/$task_id")"
    if [[ "$(jq -r .IsCompleted <<<"$task")" == "true" ]]; then
      break
    fi
    if ((SECONDS > deadline)); then
      echo "Task $task_id did not finish in time." >&2
      return 1
    fi
    sleep 3
  done
  api GET "/api/tasks/$task_id/raw" >"$work/$task_id.log"
  state="$(jq -r .State <<<"$task")"
  echo "Task $task_id ($(jq -r .Description <<<"$task")): $state"
  if [[ "$state" != "Success" ]]; then
    tail -n 60 "$work/$task_id.log"
    return 1
  fi
}

# Fails unless the task log has every expected line fragment.
expect_log() {
  local task_id="$1" fragment
  shift
  for fragment in "$@"; do
    if grep -qF -- "$fragment" "$work/$task_id.log"; then
      echo "  found: $fragment"
    else
      echo "  missing from the log of $task_id: $fragment" >&2
      return 1
    fi
  done
}

create_release() {
  local space_id="$1" project_id="$2" body
  body="$(jq -n --arg s "$space_id" --arg p "$project_id" '{SpaceIdOrName: $s, ProjectName: $p}')"
  api POST "/api/$space_id/releases/create/v1" "$body" | jq -r .ReleaseVersion
}

# Prints the server task IDs of the deployments it starts.
deploy_release() {
  local space_id="$1" project_id="$2" version="$3" environment_id="$4" tenant="${5:-}" body
  if [[ -n "$tenant" ]]; then
    body="$(jq -n --arg s "$space_id" --arg p "$project_id" --arg v "$version" --arg e "$environment_id" --arg t "$tenant" \
      '{SpaceIdOrName: $s, ProjectName: $p, ReleaseVersion: $v, EnvironmentName: $e, Tenants: [$t]}')"
    api POST "/api/$space_id/deployments/create/tenanted/v1" "$body" | jq -r '.DeploymentServerTasks[].ServerTaskId'
  else
    body="$(jq -n --arg s "$space_id" --arg p "$project_id" --arg v "$version" --arg e "$environment_id" \
      '{SpaceIdOrName: $s, ProjectName: $p, ReleaseVersion: $v, EnvironmentNames: [$e]}')"
    api POST "/api/$space_id/deployments/create/untenanted/v1" "$body" | jq -r '.DeploymentServerTasks[].ServerTaskId'
  fi
}

stage_deploy() {
  local space_id environment templated ordinary version task tenant_task events
  space_id="$(tf_output space_id)"
  environment="$(tf_output environment_name)"
  templated="$(tf_output templated_project_id)"
  ordinary="$(tf_output ordinary_project_id)"

  version="$(create_release "$space_id" "$(tf_output templated_project_name)")"
  echo "Templated project: release $version."
  task="$(deploy_release "$space_id" "$(tf_output templated_project_name)" "$version" "$environment")"
  wait_for_task "$task"
  # The template's step with its parameter values, its variable scoped to the Environments parameter, the template's
  # sensitive variable and the project's sensitive parameter value.
  expect_log "$task" "PJT-STEP-HELLO greeting=hi from the templated project colour=blue" "PJT-STEP-SECRETS token=23 password=17"

  tenant_task="$(deploy_release "$space_id" "$(tf_output templated_project_name)" "$version" "$environment" "$(tf_output tenant_name)")"
  wait_for_task "$tenant_task"
  expect_log "$tenant_task" "PJT-STEP-HELLO greeting=hi from the templated project"

  version="$(create_release "$space_id" "$(tf_output ordinary_project_name)")"
  echo "Ordinary project: release $version."
  task="$(deploy_release "$space_id" "$(tf_output ordinary_project_name)" "$version" "$environment")"
  wait_for_task "$task"
  # The process template's steps, with parameter values bound to project variables and the defaults of the account
  # and certificate parameters, then the project's own step.
  expect_log "$task" "PT-STEP-GREET message=hello from the project" "PT-STEP-ACCOUNT username=ph-deployer" \
    "PT-STEP-TOKEN length=23" "PT-STEP-CERT thumbprint=$(certificate_thumbprint)" "PROJECT-STEP greeting=hello from the project secret=23"

  # The warn policy found each deployment non-compliant and Octopus recorded it.
  events="$(api GET "/api/events?spaces=$space_id&eventCategories=CompliancePolicyEvaluatedNonCompliantWarned&take=50")"
  local project count
  for project in "$templated" "$ordinary"; do
    count="$(jq --arg p "$project" '[.Items[] | select(.RelatedDocumentIds | index($p))] | length' <<<"$events")"
    echo "Policy evaluations (non-compliant, warned) for $project: $count"
    ((count > 0)) || {
      echo "No policy evaluation recorded for $project." >&2
      return 1
    }
  done
}

certificate_thumbprint() {
  openssl x509 -in "$work/certificate.crt" -noout -fingerprint -sha1 | sed 's/.*=//; s/://g'
}

stage_change() {
  export TF_VAR_project_greeting="changed by stage 4"
  export TF_VAR_template_description_suffix=" (changed)"
  terraform -chdir="$here" apply -input=false -auto-approve -no-color
  stage_plan_empty

  local space_id ordinary value description
  space_id="$(tf_output space_id)"
  ordinary="$(tf_output ordinary_project_id)"
  value="$(api GET "/api/$space_id/variables/variableset-$ordinary" | jq -r '.Variables[] | select(.Name == "ProjectGreeting") | .Value')"
  echo "ProjectGreeting is now: $value"
  [[ "$value" == "changed by stage 4" ]]
  description="$(api GET "/api/platformhub/$git_ref/processtemplates/$(tf_output process_template_slug)" | jq -r .Description)"
  echo "Process template description is now: $description"
  [[ "$description" == *"(changed)" ]]
}

# Records what the configuration created, so stage 5 can check it is gone after the state is.
record_created() {
  local outputs
  outputs="$(terraform -chdir="$here" output -json)"
  jq '{
    space_id: .space_id.value,
    process_template_slug: .process_template_slug.value,
    project_template_slug: .project_template_slug.value,
    policy_slug: .policy_slug.value,
    account_ids: .platform_hub_account_ids.value,
    feed_ids: .platform_hub_feed_ids.value,
    certificate_id: .platform_hub_certificate_id.value,
    git_credential_id: .platform_hub_git_credential_id.value
  }' <<<"$outputs" >"$work/created.json"
}

expect_gone() {
  local what="$1" path="$2" status
  status="$(api_status "$path")"
  if [[ "$status" == "404" ]]; then
    echo "  gone: $what"
  else
    echo "  still there ($status): $what at $path" >&2
    return 1
  fi
}

expect_empty() {
  local what="$1" path="$2" filter="$3" count
  count="$(api GET "$path" | jq "$filter")"
  if [[ "$count" == "0" ]]; then
    echo "  none left: $what"
  else
    echo "  $count left: $what ($path)" >&2
    return 1
  fi
}

stage_destroy() {
  [[ -s "$work/created.json" ]] || record_created
  # Terraform deletes the project, environments and tenant that share a deployment in parallel, and Octopus can reject
  # some of those deletes with "submitted data was out of date". Run destroy once more in that case only.
  local destroy_log="$work/destroy.log"
  if ! terraform -chdir="$here" destroy -input=false -auto-approve -no-color 2>&1 | tee "$destroy_log"; then
    # Terraform wraps long errors, so join the lines before looking for the message.
    tr -s ' \n' '  ' <"$destroy_log" | grep -q "submitted data was out of date" || return 1
    log "Octopus rejected a parallel delete as out of date; running destroy again"
    terraform -chdir="$here" destroy -input=false -auto-approve -no-color
  fi

  local created failed=0 id slug
  created="$(cat "$work/created.json")"
  log "Checking that nothing created is left"
  expect_gone "space" "/api/spaces/$(jq -r .space_id <<<"$created")" || failed=1
  for id in $(jq -r '.account_ids[]' <<<"$created"); do
    expect_gone "Platform Hub account $id" "/api/platformhub/accounts/$id" || failed=1
  done
  for id in $(jq -r '.feed_ids[]' <<<"$created"); do
    expect_gone "Platform Hub feed $id" "/api/platformhub/feeds/$id" || failed=1
  done
  id="$(jq -r .certificate_id <<<"$created")"
  expect_gone "Platform Hub certificate $id" "/api/platformhub/certificates/$id" || failed=1
  id="$(jq -r .git_credential_id <<<"$created")"
  expect_gone "Platform Hub Git credential $id" "/api/platformhub/git-credentials/$id" || failed=1

  slug="$(jq -r .process_template_slug <<<"$created")"
  expect_gone "process template $slug on $git_ref" "/api/platformhub/$git_ref/processtemplates/$slug" || failed=1
  expect_empty "published versions of process template $slug" "/api/platformhub/processtemplates/$slug/versions?skip=0&take=10" 'length' || failed=1
  slug="$(jq -r .project_template_slug <<<"$created")"
  expect_gone "project template $slug on $git_ref" "/api/platformhub/$git_ref/projecttemplates/$slug" || failed=1
  expect_empty "published versions of project template $slug" "/api/platformhub/projecttemplates/$slug/versions?skip=0&take=10" '.ProjectTemplateVersions | length' || failed=1
  slug="$(jq -r .policy_slug <<<"$created")"
  expect_gone "policy $slug on $git_ref" "/api/platformhub/$git_ref/policies/$slug" || failed=1
  expect_empty "published versions of policy $slug" "/api/platformhub/policies/$slug/versions/v2?skip=0&take=10" '.Items | length' || failed=1

  log "Checking Gitea"
  local files
  files="$(gitea "/repos/$gitea_user/$gitea_repo/git/trees/$git_ref?recursive=true" | jq -r '.tree[] | select(.type == "blob") | .path')"
  for slug in $(jq -r '.process_template_slug, .project_template_slug, .policy_slug' <<<"$created"); do
    if grep -F -- "$slug" <<<"$files"; then
      echo "  files for $slug are still on $git_ref" >&2
      failed=1
    else
      echo "  no files for $slug on $git_ref"
    fi
  done
  echo "Files left on $git_ref: $(wc -l <<<"$files" | tr -d ' ') ($(tr '\n' ' ' <<<"$files"))"
  echo "Kept by design: the commits stay in the Git history ($(gitea_commit_count) commits on $git_ref), and the Platform Hub version control settings stay set (Octopus has no API to clear them)."
  ((failed == 0)) && rm -f "$work/created.json"
  return $failed
}

gitea_commit_count() {
  curl -s -o /dev/null -D - -u "$gitea_user:$gitea_password" "$gitea_url/api/v1/repos/$gitea_user/$gitea_repo/commits?sha=$git_ref&limit=1&stat=false" |
    tr -d '\r' | awk -F': ' 'tolower($1) == "x-total-count" { print $2 }'
}

stack_down() {
  log "Taking the stack down"
  compose down -v --remove-orphans
}

# --- Main ---

if [[ -n "$stage_function" ]]; then
  "$stage_function"
  exit 0
fi

if $down_only; then
  stack_down
  rm -rf "$work"
  exit 0
fi

trap print_summary EXIT

run_stage "Start Octopus and Gitea" start_stack
run_stage "Build the provider" build_provider
make_certificate
terraform_env

if $destroy_only; then
  run_stage "5. terraform destroy and leftover checks" stage_destroy
else
  run_stage "1. terraform apply" stage_apply
  run_stage "2. Second plan is empty" stage_plan_empty
  record_created
  stage3_rc=0
  run_stage "3. Deploy both projects and check the logs and policy" stage_deploy || stage3_rc=$?
  stage4_rc=0
  run_stage "4. Change through Terraform, then an empty plan" stage_change || stage4_rc=$?
  if ! $skip_destroy; then
    run_stage "5. terraform destroy and leftover checks" stage_destroy
  fi
  ((stage3_rc == 0 && stage4_rc == 0))
fi

if ! $keep_stack; then
  stack_down
  rm -rf "$work"
fi
