#!/usr/bin/env bash
set -euo pipefail

# The workflow-level queue serializes both comment channels. Only a step
# reached after authorization reserves a slot, even if the run later fails.
api="repos/$GITHUB_REPOSITORY/actions"
gh api --paginate "$api/workflows/opencode.yml/runs?per_page=100" |
  jq -ser --arg title "OpenCode PR $NUMBER" --arg id "$GITHUB_RUN_ID" '
    [.[].workflow_runs[] | select(.display_title == $title)] |
    if any(.[]; (.id | tostring) == $id) then unique_by(.id)[].id
    else error("Current PR run missing from history") end
  ' > "$RUNNER_TEMP/pr-runs"

used=1
while read -r run; do
  # filter=all includes previous attempts of this very run (Re-run).
  count=$(gh api --paginate "$api/runs/$run/jobs?filter=all&per_page=100" |
    jq -ser --arg id "$GITHUB_RUN_ID" --argjson attempt "$GITHUB_RUN_ATTEMPT" '
      [.[].jobs[] | if (.run_id == null or .run_attempt == null) then error("Incomplete job history") else . end |
       select((.run_id | tostring) != $id or .run_attempt < $attempt) |
       select(any(.steps[]?; .name == "Reserve PR attempt" and
         (.conclusion == "success" or .conclusion == "cancelled" or .conclusion == "failure")))]
      | unique_by(.id) | length')
  used=$((used + count))
  if (( used > 3 )); then
    echo limit_exhausted > "$RUNNER_TEMP/reason"
    echo "::error::PR $NUMBER: limit_exhausted (3/3); model skipped"
    exit 1
  fi
done < "$RUNNER_TEMP/pr-runs"
echo "PR $NUMBER: $used/3"
