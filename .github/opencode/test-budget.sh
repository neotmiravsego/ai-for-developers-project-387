#!/usr/bin/env bash
set -euo pipefail

# Exercise the real history reader without GitHub credentials or a model.
export GITHUB_REPOSITORY=example/calendar NUMBER=42
export GITHUB_RUN_ID=103 GITHUB_RUN_ATTEMPT=1
gh() {
  case "$3" in
    */workflows/opencode.yml/runs*)
      echo '{"workflow_runs":[{"id":103,"display_title":"OpenCode PR 42"},{"id":102,"display_title":"OpenCode PR 42"}]}'
      echo '{"workflow_runs":[{"id":101,"display_title":"OpenCode PR 42"},{"id":99,"display_title":"OpenCode PR 12"}]}' ;;
    */runs/101/jobs*) jobs 101 success skipped ;;
    */runs/102/jobs*) jobs 102 cancelled ;;
    */runs/103/jobs*) jobs 103 success ;;
    *) return 2 ;;
  esac
}
jobs() {
  local run=$1
  shift
  jq -cn --argjson run "$run" --args '
    {jobs:[$ARGS.positional | to_entries[] |
      {run_id:$run, id:($run * 10 + .key), run_attempt:(.key+1),
       steps:[{name:"Reserve PR attempt",conclusion:.value}]}]}' "$@"
}
export -f gh jobs
export RUNNER_TEMP
RUNNER_TEMP=$(mktemp -d)
script="$(dirname "$0")/budget.sh"
bash "$script" | grep -Fx 'PR 42: 3/3'
export GITHUB_RUN_ATTEMPT=2
if bash "$script" > "$RUNNER_TEMP/refusal"; then exit 1; fi
grep -q 'model skipped' "$RUNNER_TEMP/refusal"
test "$(cat "$RUNNER_TEMP/reason")" = limit_exhausted
export NUMBER=999
if bash "$script" 2> "$RUNNER_TEMP/missing"; then exit 1; fi
grep -q 'missing from history' "$RUNNER_TEMP/missing"
echo "Budget: pagination, isolation, skipped, cancellation, Re-run and missing history OK"
