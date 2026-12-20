#!/usr/bin/env bash
set -euo pipefail

# Only the title, Markdown and sibling numbers come from the model.
case "$ISSUE_SKILL" in
  to-spec) marker='<!-- opencode-draft:to-spec -->' ;;
  to-tickets) marker='<!-- opencode-ticket-graph -->' ;;
  *) exit 1 ;;
esac
jq -se --arg marker "$marker" 'any(.[]; .author == "github-actions[bot]" and
  (.body | startswith($marker)))' discussion.jsonl >/dev/null

request=$(jq -ce -s '
  select(length == 1) | .[0] |
  select(.title | type == "string" and length <= 200 and test("\\S")) |
  select(.body | type == "string" and test("\\S")) |
  select(.blockedBy | type == "array" and all(.[]; type == "number" and . > 0 and . == floor))
' issue-request.json)
title=$(jq -r .title <<< "$request")
parent=$(gh issue view "$NUMBER" --repo "$GITHUB_REPOSITORY" --json number,title,body,state,subIssues)
jq -e --arg title "$title" --argjson request "$request" '
  .state == "OPEN" and
  all(.subIssues.nodes[]; .title != $title) and
  (($request.blockedBy - [.subIssues.nodes[].number]) | length == 0)
' <<< "$parent" >/dev/null

args=(--repo "$GITHUB_REPOSITORY" --parent "$NUMBER" --label ready-for-agent)
if [[ "$ISSUE_SKILL" == to-spec ]]; then
  jq -e '.subIssues.totalCount == 0' <<< "$parent" >/dev/null
elif [[ $(jq '.blockedBy | length' <<< "$request") -gt 0 ]]; then
  args+=(--blocked-by "$(jq -r '.blockedBy | join(",")' <<< "$request")")
fi
{
  jq -r .body <<< "$request"
  printf '\n[Источник](%s/%s/issues/%s)\n' "$GITHUB_SERVER_URL" "$GITHUB_REPOSITORY" "$NUMBER"
} | gh issue create "${args[@]}" --title "$title" --body-file -
