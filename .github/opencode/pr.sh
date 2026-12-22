#!/usr/bin/env bash
set -euo pipefail

pr="$RUNNER_TEMP/pr.json"
head=$(jq -er '.head.sha' "$pr")
branch=$(jq -er '.head.ref' "$pr")
git check-ref-format "refs/heads/$branch"

check_target() {
  jq -e --arg repo "$GITHUB_REPOSITORY" --arg branch "$branch" --arg head "$head" '
    .state == "open" and .head.repo.full_name == $repo and
    .head.ref == $branch and .head.sha == $head and
    .head.ref != .base.ref and .head.ref != .head.repo.default_branch and
    .head.ref != "main" and (.head.ref | startswith("release/") | not)
  ' "$1" >/dev/null || { echo "Unsafe or stale PR target" >&2; exit 1; }
}

case "$1" in
  prepare)
    if [[ "$EDIT" == true ]]; then
      check_target "$pr"
      jq -e --arg head "$head" '
        (.comment.body | length) <= 2000 and
        (.pull_request == null or
          (.pull_request.head.sha == $head and .comment.commit_id == $head))
      ' "$GITHUB_EVENT_PATH" >/dev/null || { echo "Stale review or oversized request" >&2; exit 1; }
    fi
    base=$(jq -er '.base.sha' "$pr")
    git -c credential.helper= -c 'credential.helper=!gh auth git-credential' \
      fetch --no-tags --unshallow origin "$base" "$head"
    git diff --no-ext-diff "$base...$head" > pr.diff
    # Keep the CLI, workflow helpers and agent configuration from the trusted checkout.
    paths=(backend frontend/src contract/src e2e)
    git ls-tree -r "$head" -- "${paths[@]}" > "$RUNNER_TEMP/tree"
    if grep -Eq '^(120000|160000) |[/.](opencode|git)(/|$)' "$RUNNER_TEMP/tree"; then
      echo "Unexpected symlink, submodule or nested configuration" >&2
      exit 1
    fi
    git restore --source="$head" --worktree -- "${paths[@]}"
    ;;
  commit)
    # Build a tree on the exact PR parent, including files outside sparse checkout.
    export GIT_INDEX_FILE="$RUNNER_TEMP/pr-index"
    git read-tree "$head"
    git add -u -- frontend/src/pages e2e/tests backend/internal/{domain,httpapi,storage}
    git diff --cached --check "$head"
    git diff --cached --name-status --no-renames "$head" > "$RUNNER_TEMP/changes"
    if grep -Evq '^M[[:space:]](frontend/src/pages/[A-Za-z0-9_-]+\.tsx|e2e/tests/[A-Za-z0-9_-]+\.spec\.ts|backend/internal/(domain|httpapi|storage)/[A-Za-z0-9_-]+\.go)$' "$RUNNER_TEMP/changes"; then
      echo "Unexpected file or change type" >&2
      exit 1
    fi
    test -z "$(git diff --cached --summary "$head")"
    test -s "$RUNNER_TEMP/changes" || exit 0
    message="test(e2e): дополнить проверку по комментарию (#$NUMBER)"
    if grep -q 'backend/internal/' "$RUNNER_TEMP/changes"; then
      message="test(booking): дополнить проверки по комментарию (#$NUMBER)"
      if grep -Evq '(_test\.go|\.spec\.ts)$' "$RUNNER_TEMP/changes"; then
        message="fix(booking): учесть замечание к бронированию (#$NUMBER)"
      fi
    elif grep -q 'frontend/src/pages/' "$RUNNER_TEMP/changes"; then
      message="fix(ui): учесть замечание к интерфейсу (#$NUMBER)"
    fi
    commit=$(git -c user.name=opencode-agent -c user.email=opencode-agent@users.noreply.github.com \
      commit-tree "$(git write-tree)" -p "$head" -m "$message")
    echo "commit=$commit" >> "$GITHUB_OUTPUT"
    ;;
  publish)
    : "${GH_TOKEN:?Missing agent token}"
    : "${COMMIT:?Missing validated commit}"
    gh api "repos/$GITHUB_REPOSITORY/pulls/$NUMBER" > "$RUNNER_TEMP/current.json"
    check_target "$RUNNER_TEMP/current.json"
    test "$(git rev-parse "$COMMIT^")" = "$head"
    git -c credential.helper= -c 'credential.helper=!gh auth git-credential' \
      push --force-with-lease="refs/heads/$branch:$head" origin "$COMMIT:refs/heads/$branch"
    ;;
  *) exit 2 ;;
esac
