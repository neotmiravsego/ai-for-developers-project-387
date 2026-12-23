#!/usr/bin/env bash
set -euo pipefail

# Use a private index and an empty working tree, with no remote calls or model.
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git clone --quiet --local --no-hardlinks --no-checkout . "$tmp/repo"
export GITHUB_WORKSPACE="$PWD" GITHUB_SERVER_URL=https://example.org
export GITHUB_REPOSITORY=example/calendar GITHUB_RUN_ID=42 GITHUB_RUN_ATTEMPT=2
export OPENCODE_MODEL=opencode-go/hy4-flash
script="$PWD/.github/opencode/todo-audit.sh"
unset GH_TOKEN GITHUB_TOKEN OPENCODE_API_KEY
cd "$tmp/repo"
GITHUB_SHA=$(git rev-parse HEAD)
export GITHUB_SHA
mkdir -p frontend/src/api/generated
echo '// TODO: ignore generated file' > frontend/src/api/generated/sdk.ts
echo 'TODO: ignore docs' > README.md
git add README.md frontend/src/api/generated/sdk.ts

gh() {
  [[ "$*" == "api --paginate repos/$GITHUB_REPOSITORY/issues?state=all&per_page=100" ]] || return 2
  echo '[{"number":1,"title":"Old","state":"closed","html_url":"https://example.org/1"},{"pull_request":{}}]'
  [[ "$CASE" != partial ]] || return 1
  echo '[{"number":2,"title":"Open","state":"open","html_url":"https://example.org/2","body":"PRIVATE_INDEX"}]'
  echo '[{"number":3,"title":"Journal","state":"open","html_url":"https://example.org/3",
          "user":{"login":"github-actions[bot]"},"body":"<!-- calendar-audit:journal:v1 -->"}]'
  if [[ "$CASE" != training ]]; then
    echo '[{"number":4,"title":"Example","state":"closed","html_url":"https://example.org/4",
            "user":{"login":"github-actions[bot]"},"body":"<!-- calendar-audit:finding:training-empty-name-v1 -->"}]'
  fi
}
curl() {
  grep -Fxq 'Authorization: Bearer fixture' || return 1
  [[ "$CASE" != quota ]] || return 1
  echo '{"usage":{"rolling":{"status":"ok"},"weekly":{"status":"ok"},"monthly":{"status":"ok"}}}'
}
timeout() {
  test -z "${GH_TOKEN:-}" && test "$PWD" = "$RUNNER_TEMP/audit" || return 1
  [[ "$*" == *'--agent plan --model opencode-go/hy4-flash --format json'* ]] || return 1
  if [[ -f training.md && "$CASE" != training ]]; then
    jq -se 'map(.number) == [1,2,4] and .[2].training' issues.jsonl >/dev/null || return 1
  else
    jq -se 'map(.number) == [1,2]' issues.jsonl >/dev/null || return 1
  fi
  touch "$RUNNER_TEMP/model-called"
  local training=null findings='[]' summary='Подтверждённых TODO/FIXME не обнаружено.' result=complete
  if [[ -f training.md ]]; then
    [[ "$*" == *'Прочитай training.md'* ]] || return 1
    grep -q 'вымышленный' training.md || return 1
    training='{"source":"demo/example.ts:1","quote":"TODO: добавить проверку пустого имени","problem":"Пустое имя","impact":"Ошибка","priority":"Низкий","action":"Проверить","issue":null}'
  fi
  case "$CASE" in
    timeout) echo PRIVATE_PARTIAL; return 124 ;;
    invalid) echo '{"type":"error"}'; return ;;
    incomplete) result=incomplete; summary='Не удалось прочитать файл' ;;
    missed) training=null ;;
    invented) findings="[$training]" ;;
    wrong_link) training=$(jq -c '.issue=1' <<< "$training") ;;
    repeat) training=$(jq -c '.issue=4' <<< "$training") ;;
    real|mixed|wrong_demo)
      findings='[{"source":"app.ts:1","quote":"FIXME: check date","problem":"Date","impact":"Error","priority":"High","action":"Validate","issue":1}]'
      if [[ "$CASE" == wrong_demo ]]; then findings=$(jq -c '.[0].issue=4' <<< "$findings"); fi
      summary='Одна находка' ;;
  esac
  jq -cn --arg status "$result" --arg summary "$summary" --argjson findings "$findings" --argjson training "$training" \
    '{type:"text",part:{text:({$status,$summary,$findings,$training}|tojson)}}'
}
export -f gh curl timeout

for CASE in clean scheduled training repeat wrong_link missed invented partial quota timeout invalid incomplete real mixed wrong_demo; do
  export CASE RUNNER_TEMP="$tmp/$CASE" GITHUB_EVENT_NAME=workflow_dispatch TRAINING=false
  mkdir "$RUNNER_TEMP"
  export GITHUB_STEP_SUMMARY="$RUNNER_TEMP/summary.md"
  reports="$RUNNER_TEMP/reports"
  case "$CASE" in
    scheduled) GITHUB_EVENT_NAME=schedule; TRAINING=true ;;
    training|repeat|wrong_link|missed|invented|mixed|wrong_demo) TRAINING=true ;;
    real) echo '// FIXME: check date' > app.ts; git add app.ts ;;
  esac
  outcome=skipped
  if GH_TOKEN=fixture bash "$script" collect; then
    outcome=failure
    if OPENCODE_API_KEY=fixture bash "$script" analyze > "$RUNNER_TEMP/log" 2>&1; then outcome=success; fi
  fi
  status=incomplete
  if ANALYSIS_OUTCOME="$outcome" bash "$script" finish; then status=complete; fi
  jq -e --arg status "$status" '.status == $status and .sha == env.GITHUB_SHA and
    .url == "https://example.org/example/calendar/actions/runs/42/attempts/2"' "$reports/metadata.json" >/dev/null
  cmp "$GITHUB_STEP_SUMMARY" "$reports/todo-audit.md"
  cmp "$reports/candidates.txt" "$RUNNER_TEMP/audit/candidates.txt"
  if grep -ERq 'PRIVATE_|fixture' "$reports"; then exit 1; fi
  case "$CASE" in
    clean|scheduled|training|repeat|real|mixed)
      test "$status" = complete
      test -s "$reports/agent.json"
      jq -e '.status == "complete"' "$reports/agent.json" >/dev/null ;;
    *)
      test "$status" = incomplete
      test ! -f "$reports/agent.json"
      grep -q 'Проверка не завершена' "$GITHUB_STEP_SUMMARY" ;;
  esac
  case "$CASE" in
    clean|scheduled)
      test ! -f "$reports/training.md"
      grep -Fxq 'Совпадений: 0' "$reports/candidates.txt"
      # Compare the entire summary, including its end, regardless of JSON formatting.
      date_utc=$(jq -er .date "$reports/metadata.json")
      cat > "$RUNNER_TEMP/expected.md" <<EOF
# Аудит TODO/FIXME · Календарь звонков

$date_utc · SHA $GITHUB_SHA · [Запуск Actions](https://example.org/example/calendar/actions/runs/42/attempts/2)

Реальных находок — 0.

Подтверждённых TODO/FIXME не обнаружено.

EOF
      diff -u "$RUNNER_TEMP/expected.md" "$GITHUB_STEP_SUMMARY" ;;
    missed|invented|wrong_link|wrong_demo) cmp "$RUNNER_TEMP/audit/training.md" "$reports/training.md" ;;
    training) test -s "$reports/training.md"; grep -q 'Учебный пример' "$GITHUB_STEP_SUMMARY"
              grep -q 'Реальных находок — 0' "$GITHUB_STEP_SUMMARY" ;;
    repeat) grep -Fq '[#4](https://example.org/4) (closed)' "$GITHUB_STEP_SUMMARY" ;;
    mixed) grep -q 'Реальных находок — 1' "$GITHUB_STEP_SUMMARY"
           grep -q 'Учебный пример' "$GITHUB_STEP_SUMMARY" ;;
    partial|quota) test ! -e "$RUNNER_TEMP/model-called" ;;
    incomplete) grep -q 'Не удалось прочитать файл' "$GITHUB_STEP_SUMMARY" ;;
    real) grep -Fq '[#1](https://example.org/1) (closed)' "$GITHUB_STEP_SUMMARY" ;;
  esac
  echo "Audit: $CASE -> $status OK"
done

bash "$GITHUB_WORKSPACE/.github/opencode/test-audit-publish.sh" "$tmp"
