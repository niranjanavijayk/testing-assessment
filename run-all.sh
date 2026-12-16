#!/usr/bin/env bash
# Runs API + backend tests (Go) and UI tests (Playwright, 3 users). Saves outputs into evidence/reports/
set -u
ROOT="$(cd "$(dirname "$0")" && pwd)"
mkdir -p "$ROOT/evidence/reports"

echo "=== 1/2  API + Backend tests (Go) ==="
(cd "$ROOT/api-tests" && go test -v ./... 2>&1 | tee "$ROOT/evidence/reports/api-go-test-output.txt")
cp "$ROOT/api-tests/results/api-test-results.md" "$ROOT/evidence/reports/" 2>/dev/null

echo "=== 2/2  UI tests (Playwright, 3 users) ==="
cd "$ROOT/ui-tests"
[ -d node_modules ] || { npm install && npx playwright install chromium; }
node run-all-users.js
echo "Done. See evidence/reports/ and ui-tests/reports/<user>/index.html"
