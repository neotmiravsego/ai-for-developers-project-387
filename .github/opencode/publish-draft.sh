#!/usr/bin/env bash
set -euo pipefail

# The workflow verifies the caller. Only accept a bot draft from this same discussion.
repo="repos/$GITHUB_REPOSITORY"
source="$GITHUB_SERVER_URL/$GITHUB_REPOSITORY/issues/$NUMBER#issuecomment-$DRAFT_ID"
gh api "$repo/issues/comments/$DRAFT_ID" |
  jq -er --arg source "$source" '
    select(.html_url == $source and .user.login == "github-actions[bot]" and .created_at == .updated_at) |
    .body | gsub("\r\n"; "\n") |
    split("\n") |
    select(.[0] == "<!-- opencode-draft:to-spec -->" or .[0] == "<!-- opencode-draft:to-tickets -->") |
    [.[2:][] | select(startswith("    ")) | .[4:]] |
    select(.[1] == "") |
    {title:.[0], body:(.[2:] | join("\n"))} |
    select((.title | length) <= 200 and (.title | test("\\S")) and (.body | test("\\S")))' \
    > "$RUNNER_TEMP/draft.json"

marker="<!-- approved-draft:$DRAFT_ID -->"
existing=$(gh api --paginate "$repo/issues?state=all&per_page=100" |
  jq -r --arg marker "$marker" '.[] | select(.user.login == "github-actions[bot]" and
    (.pull_request == null) and ((.body // "") | contains($marker))) | .html_url')
if [[ -z "$existing" ]]; then
  title=$(jq -r .title "$RUNNER_TEMP/draft.json")
  {
    jq -r .body "$RUNNER_TEMP/draft.json"
    printf '\n[Согласованный черновик](%s)\n%s\n' "$source" "$marker"
  } > "$RUNNER_TEMP/body.md"
  existing=$(gh issue create --repo "$GITHUB_REPOSITORY" --title "$title" \
    --body-file "$RUNNER_TEMP/body.md" --label ready-for-agent)
fi
gh issue comment "$NUMBER" --repo "$GITHUB_REPOSITORY" --body "Опубликовано: $existing"
