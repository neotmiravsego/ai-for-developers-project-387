#!/usr/bin/env bash
set -euo pipefail

# Reuse the successful and failed reports produced by test-audit.sh.
export STORE="$1/github" GITHUB_REF=refs/heads/main GITHUB_EVENT_NAME=workflow_dispatch
export PATH="$STORE/bin:$PATH"
mkdir -p "$STORE/bin"
echo '[{"number":1,"user":{"login":"owner"},"state":"closed","body":"Old issue"},
       {"number":2,"user":{"login":"user"},"state":"open","body":"<!-- calendar-audit:journal:v1 -->"}]' > "$STORE/issues"
echo '[]' > "$STORE/comments"
echo '[]' > "$STORE/updates"
cat > "$STORE/bin/gh" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
test "$GH_TOKEN" = fixture
test -z "${OPENCODE_API_KEY:-}"
case "$1 $2" in
  'api --paginate')
    test "$3" = --slurp
    case "$4" in
      'repos/example/calendar/issues?state=all&per_page=100') file=issues ;;
      'repos/example/calendar/issues/3/comments?per_page=100') file=comments ;;
      'repos/example/calendar/issues/5/comments?per_page=100') file=updates ;;
      *) exit 3 ;;
    esac
    jq '[.[0:1],.[1:]]' "$STORE/$file"
    if [[ "${FAIL:-}" == "$file" ]]; then exit 1; fi ;;
  'issue create')
    [[ "$3 $4 $5 $7 $8" == '--repo example/calendar --title --body-file -' ]] || exit 1
    number=$(jq 'length+1' "$STORE/issues")
    jq --arg title "$6" --arg body "$(cat)" --argjson number "$number" \
       '. + [{$number,$title,$body,state:"open",user:{login:"github-actions[bot]"}}]' \
       "$STORE/issues" > "$STORE/new"
    mv "$STORE/new" "$STORE/issues"
    echo "https://example.org/example/calendar/issues/$number" ;;
  'issue comment')
    case "$*" in
      'issue comment 3 --repo example/calendar --body-file -') file=comments ;;
      'issue comment 5 --repo example/calendar --body-file -') file=updates ;;
      *) exit 1 ;;
    esac
    if [[ "$file" == comments && "${FAIL:-}" == write ]]; then exit 1; fi
    jq --arg body "$(cat)" '. + [{$body,user:{login:"github-actions[bot]"}}]' \
       "$STORE/$file" > "$STORE/new"
    mv "$STORE/new" "$STORE/$file" ;;
  *) exit 2 ;;
esac
STUB
chmod +x "$STORE/bin/gh"

publish() {
  FAIL="${FAIL:-}" RUNNER_TEMP="$1/$2" TRAINING="$3" GH_TOKEN=fixture node "$GITHUB_WORKSPACE/.github/opencode/publish-audit.mjs"
}
counts() {
  test "$(jq length "$STORE/issues")" = "$1"
  test "$(jq length "$STORE/comments")" = "$2"
}

publish "$1" clean false > "$STORE/log"
counts 3 1
jq -e '.[2].title | startswith("Журнал аудита")' "$STORE/issues" >/dev/null
jq -e '.[0].body | contains("Подтверждённых TODO/FIXME не обнаружено") and
  contains("/actions/runs/42/attempts/2")' "$STORE/comments" >/dev/null

# No write on stale or incomplete data or failed lookups.
for endpoint in issues comments; do
  if FAIL="$endpoint" publish "$1" training true > "$STORE/log" 2>&1; then exit 1; fi
done
if publish "$1" incomplete false > "$STORE/log" 2>&1; then exit 1; fi
if GITHUB_RUN_ATTEMPT=3 publish "$1" training true > "$STORE/log" 2>&1; then exit 1; fi
if GITHUB_REF=refs/heads/feature publish "$1" training true > "$STORE/log" 2>&1; then exit 1; fi
if publish "$1" training false > "$STORE/log" 2>&1; then exit 1; fi
counts 3 1

# A failure after issue creation must not duplicate that issue on retry.
if FAIL="write" publish "$1" training true > "$STORE/log" 2>&1; then exit 1; fi
counts 4 1
publish "$1" training true > "$STORE/log"
counts 4 2
jq -e '.[3] | (.title | startswith("[Учебная задача]")) and
  (.body | contains("Вымышленный пример") and contains("demo/example.ts:1") and
   contains("Проверить") and contains("/actions/runs/42/attempts/2"))' "$STORE/issues" >/dev/null
jq -e '.[1].body | contains("Учебная задача") and contains("/issues/4")' "$STORE/comments" >/dev/null
# A scheduled run between two demonstrations should not repeat either result.
GITHUB_EVENT_NAME=schedule publish "$1" scheduled false > "$STORE/log"
publish "$1" training true > "$STORE/log"
grep -q 'Повторный комментарий пропущен' "$STORE/log"
counts 4 2

# The agent identified a closed issue. Only reference it in the journal.
publish "$1" real false > "$STORE/log"
counts 4 3
grep -q '/issues/1)' "$STORE/log"

# Keep that link even when a later model answer misses the original issue.
answer="$1/real/reports/agent.json"
jq '.findings[0].issue=null' "$answer" > "$STORE/new"
mv "$STORE/new" "$answer"
publish "$1" real false > "$STORE/log"
counts 4 3
grep -q '/issues/1)' "$STORE/log"

# A new finding with a duplicate entry in the same answer gets one issue.
echo 'app.ts:1:// FIXME: check date format' > "$1/real/reports/candidates.txt"
jq '.findings[0].issue=null | .findings[0].quote="FIXME: check date format" |
  .findings[0].problem="Check @owner\n<!-- fake -->" |
  .findings += .findings' "$answer" > "$STORE/new"
mv "$STORE/new" "$answer"
publish "$1" real false > "$STORE/log"
counts 5 4
jq -e '.[4] | (.title | contains("@owner") | not) and
  (.body | contains("app.ts:1") and contains("FIXME: check date") and contains("Validate") and
   (contains("<!-- fake -->") | not))' "$STORE/issues" >/dev/null
# Different run, moved line and different model wording, same source comment.
echo 'app.ts:8:date(); // FIXME:  check date format' > "$1/real/reports/candidates.txt"
jq '.findings |= map(.source="app.ts:8" | .quote="FIXME:  check date format" | .problem="Different description")' "$answer" > "$STORE/new"
mv "$STORE/new" "$answer"
meta="$1/real/reports/metadata.json"
jq '.run="43" | .url |= sub("/42/";"/43/")' "$meta" > "$STORE/new"
mv "$STORE/new" "$meta"
GITHUB_RUN_ID=43 publish "$1" real false > "$STORE/log"
grep -q 'Повторный комментарий пропущен' "$STORE/log"
counts 5 4

# New evidence on an open audit issue. A failed journal write must not repeat
# the comment, even on retry with the identical report.
echo 'app.ts:9:// FIXME: also validate date range' > "$1/real/reports/candidates.txt"
jq '.findings=[.findings[0] + {source:"app.ts:9",quote:"FIXME: also validate date range",issue:5}]' \
  "$answer" > "$STORE/new"
mv "$STORE/new" "$answer"
export GITHUB_RUN_ID=43
if FAIL="updates" publish "$1" real false > "$STORE/log" 2>&1; then exit 1; fi
test "$(jq length "$STORE/updates")" = 0
if FAIL="write" publish "$1" real false > "$STORE/log" 2>&1; then exit 1; fi
counts 5 4
publish "$1" real false > "$STORE/log"
counts 5 5
jq -e 'length == 1 and (.[0].body | contains("also validate date range"))' "$STORE/updates" >/dev/null

# An untrusted issue or journal cannot be used as the destination of an example.
jq '.training.issue=1' "$1/training/reports/agent.json" > "$STORE/new"
mv "$STORE/new" "$1/training/reports/agent.json"
jq '.[3].user.login="user"' "$STORE/issues" > "$STORE/new"
mv "$STORE/new" "$STORE/issues"
if GITHUB_RUN_ID=42 publish "$1" training true > "$STORE/log" 2>&1; then exit 1; fi
counts 5 5
echo 'Audit publication: journal, findings, training, retry, deduplication and refusal OK'
