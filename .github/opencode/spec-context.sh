#!/usr/bin/env bash
set -euo pipefail

api="repos/$GITHUB_REPOSITORY"
url="$GITHUB_SERVER_URL/$GITHUB_REPOSITORY/issues/$NUMBER#issuecomment-"
test "$(gh api "$api/collaborators/$GITHUB_REPOSITORY_OWNER/permission" --jq .permission)" = admin
command=$(jq -er '.comment.body' "$GITHUB_EVENT_PATH")
read -r -a args <<< "$command"
[[ "$command" != *$'\n'* && ${#args[@]} -ge 5 && ${#args[@]} -le 6 ]]
[[ "${args[0]} ${args[1]}" == "/oc implement-spec" ]]
approval=${args[${#args[@]}-1]}
id=${approval#"$url"}
[[ "$approval" == "$url$id" && "$id" =~ ^[1-9][0-9]*$ ]]
spec=${args[2]#\#}
[[ "${args[2]}" == "#$spec" && "$spec" =~ ^[1-9][0-9]*$ ]]
ctx="$RUNNER_TEMP/spec"
mkdir "$ctx"
gh api "$api/issues/comments/$id" | jq -e --arg owner "$GITHUB_REPOSITORY_OWNER" --arg url "$approval" \
  'select(.user.login == $owner and .html_url == $url) | {html_url,body}' > "$ctx/approval.json"
gh api "$api/issues/$NUMBER/sub_issues?per_page=100" |
  jq -e --argjson n "$spec" '.[] | select(.number == $n and .state == "open") | {number,title,body,html_url}' > "$ctx/spec.json"
gh api "$api/issues/$spec/sub_issues?per_page=100" |
  jq -e '[.[] | select(.state == "open") | {number,title,body,html_url}]' > "$ctx/tickets.json"
seen='[]'
for arg in "${args[@]:3:${#args[@]}-4}"; do
  ticket=${arg#\#}
  [[ "$arg" == "#$ticket" && "$ticket" =~ ^[1-9][0-9]*$ ]]
  gh api "$api/issues/$ticket/dependencies/blocked_by?per_page=100" |
    jq -e --argjson seen "$seen" --arg repo "$GITHUB_REPOSITORY" '
      length < 100 and all(.[]; .state == "closed" or
        ((.repository_url | endswith("/" + $repo)) and (.number as $n | $seen | index($n) != null)))' >/dev/null
  seen=$(jq -c --argjson n "$ticket" '. + [$n]' <<< "$seen")
done
jq -e --argjson seen "$seen" 'map(.number) | sort == ($seen | sort)' "$ctx/tickets.json" >/dev/null
jq -e --argjson spec "$spec" --argjson seen "$seen" '
  .body as $body | all(([$spec] + $seen)[]; . as $n | $body | test("#\($n)\\b"))' "$ctx/approval.json" >/dev/null
jq '.issue | {number,title,body,html_url}' "$GITHUB_EVENT_PATH" > "$ctx/source.json"
jq -r '.[]' <<< "$seen" > "$ctx/order"
