#!/usr/bin/env bash
set -euo pipefail

# Run the real orchestrator in an isolated two-ticket repo. No network or model.
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export RUNNER_TEMP="$tmp/run" BRANCH=integration NUMBER=6 GITHUB_RUN_ID=123
export GITHUB_SERVER_URL=https://example.org GITHUB_REPOSITORY=example/calendar
export OPENCODE_API_KEY=fixture OPENCODE_MODEL=opencode-go/glm-5.3
export PATH="$tmp/bin:$PATH"
mkdir -p "$tmp/bin" "$tmp/repo/.github/opencode/node_modules/.bin" "$RUNNER_TEMP/spec"
cp .github/opencode/{implement.sh,pr-body.awk,check-go.sh} "$tmp/repo/.github/opencode/"
cp .github/pull_request_template.md "$tmp/repo/.github/"
cd "$tmp/repo"
cat > "$tmp/bin/curl" <<'STUB'
#!/usr/bin/env bash
set -eu
test "$*" = '-qfsS --max-time 10 -H @- https://opencode.ai/inference/go/v1/usage'
grep -Fxq 'Authorization: Bearer fixture'
echo check >> "$RUNNER_TEMP/usage-checks"
jq -cn --arg status "${WEEKLY:-ok}" '{usage:{rolling:{status:"ok"},weekly:{status:$status},monthly:{status:"ok"}}}'
STUB
cat > "$tmp/bin/timeout" <<'STUB'
#!/usr/bin/env bash
set -eu
[[ $1 == -k && $2 == 10s && $3 =~ ^[1-9][0-9]*s$ ]]
shift 3
exec "$@"
STUB
cat > "$tmp/bin/mise" <<'STUB'
#!/usr/bin/env bash
set -eu
test "$*" = "run generate"
test -z "${OPENCODE_API_KEY:-}"
echo generated > contract/openapi.yaml
STUB
cat > .github/opencode/node_modules/.bin/opencode <<'STUB'
#!/usr/bin/env bash
set -eu
edits=$(jq -r '[.permissions[] | select(.action=="edit") | .resource] | join(" ")' <<< "$OPENCODE_CONFIG_CONTENT")
echo "$edits" >> "$RUNNER_TEMP/calls"
answer=OK
case "$edits" in
  contract/*) echo booking >> contract/src/main.tsp ;;
  *backend*frontend*) echo 'Combined backend/UI session exceeded deadline' >&2; exit 124 ;;
  *storage*httpapi*) echo upcoming >> backend/internal/httpapi/upcoming_test.go ;;
  *storage*) echo storage >> backend/internal/storage/booking.go ;;
  *httpapi*) echo http >> backend/internal/httpapi/booking_test.go ;;
  *frontend*)
    echo ui >> frontend/src/pages/Booking.tsx
    echo test >> e2e/tests/booking.spec.ts
    if [[ "${FAIL_UI:-}" == yes ]]; then
      jq -cn 'range(25) | {type:"text",part:{text:"PRIVATE_PARTIAL"}}'
      exit 124
    fi ;;
  '') case "$*" in
        *CLEAN*) answer=CLEAN ;;
        *'## Риск'*) answer=$'## Изменения\nA\n## Сценарии\nB\n## Риск\nC\n## Способ отката\nD' ;;
      esac ;;
  *) exit 2 ;;
esac
[[ "$*" == *"--model opencode-go/glm-5.3 "* ]]
jq -cn --arg text "$answer" '{type:"text",part:{text:$text}}'
STUB
chmod +x "$tmp/bin/"* .github/opencode/node_modules/.bin/opencode
printf '8\n9\n' > "$RUNNER_TEMP/spec/order"
echo '{"number":7}' > "$RUNNER_TEMP/spec/spec.json"
echo '{"html_url":"https://example.org/approval"}' > "$RUNNER_TEMP/spec/approval.json"
echo '[{"number":8,"title":"Guest"},{"number":9,"title":"Owner"}]' > "$RUNNER_TEMP/spec/tickets.json"
echo '{}' > opencode.json
mkdir -p contract/{src,node_modules} frontend/src/{pages,api/generated} e2e/tests backend/internal/{api,storage,httpapi,domain}
touch contract/src/main.tsp frontend/src/api/generated/sdk.ts backend/internal/{api/api.gen.go,domain/booking.go}
touch e2e/tests/booking.spec.ts frontend/src/pages/Booking.tsx backend/internal/{storage/booking.go,httpapi/booking_test.go}
git init -q
git config user.name test
git config user.email test@example.org
git add -f -- .github/pull_request_template.md opencode.json contract backend frontend e2e
git commit -qm base
base=$(git rev-parse HEAD)
if WEEKLY=rate-limited bash .github/opencode/check-go.sh 2> "$tmp/refusal"; then exit 1; fi
grep -q 'Model skipped' "$tmp/refusal"
: > "$RUNNER_TEMP/usage-checks"
bash .github/opencode/implement.sh > "$tmp/log" || { cat "$tmp/log"; exit 1; }
test "$(git log --reverse --format=%s "$base..HEAD")" = $'feat(booking): Guest (#8)\nfeat(booking): Owner (#9)'
test "$(wc -l < "$RUNNER_TEMP/usage-checks")" -eq "$(wc -l < "$RUNNER_TEMP/calls")"
test "$(cat "$RUNNER_TEMP/reviewed")" = "$(git rev-parse HEAD)"
grep -q 'Closes #9' "$RUNNER_TEMP/pr.md"
test "$(grep -c frontend "$RUNNER_TEMP/calls")" = 2
test "$(grep -c httpapi "$RUNNER_TEMP/calls")" = 2
test "$(grep -c storage "$RUNNER_TEMP/calls")" = 2

git checkout -q "$base"
mv spec-input "$tmp/previous-input"
export BRANCH=interrupted FAIL_UI=yes RUNNER_TEMP="$tmp/failure"
mkdir "$RUNNER_TEMP"
cp -R "$tmp/run/spec" "$RUNNER_TEMP/"
rc=0
bash .github/opencode/implement.sh > "$tmp/log" 2>&1 || rc=$?
test "$rc" = 124
test "$(cat "$RUNNER_TEMP/reason")" = timeout
grep -q 'ticket-8-ui events=25' "$tmp/log"
grep -q 'ticket-8-ui.*exit=124.*events=25' "$tmp/log"
if grep -q PRIVATE_PARTIAL "$tmp/log"; then exit 1; fi
test ! -f "$RUNNER_TEMP/reviewed"
test ! -f "$RUNNER_TEMP/pr.md"
test "$(git rev-parse HEAD)" = "$base"
echo 'Implementation: split sessions, ordered commits and timeout before publication OK'
