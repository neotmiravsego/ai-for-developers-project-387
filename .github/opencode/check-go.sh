#!/usr/bin/env bash
set -euo pipefail

[[ "$OPENCODE_MODEL" == opencode-go/* ]] || exit 0
: "${OPENCODE_API_KEY:?Missing OpenCode key}"

# Send the key through stdin. Keep the workspace's usage out of public logs.
if ! printf 'Authorization: Bearer %s\n' "$OPENCODE_API_KEY" |
  curl -qfsS --max-time 10 -H @- https://opencode.ai/inference/go/v1/usage |
  jq -e '[.usage.rolling, .usage.weekly, .usage.monthly] | all(.status == "ok")' >/dev/null; then
  echo '::error::OpenCode Go unavailable. Check the key (401), subscription (403) and usage limits. Model skipped.' >&2
  exit 1
fi
echo "OpenCode Go: $OPENCODE_MODEL"
