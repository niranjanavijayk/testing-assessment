# Windows PowerShell version of run-all.sh
$root = $PSScriptRoot
New-Item -ItemType Directory -Force "$root\evidence\reports" | Out-Null
Write-Host "=== 1/2 API + Backend tests (Go) ==="
Push-Location "$root\api-tests"
go test -v ./... 2>&1 | Tee-Object "$root\evidence\reports\api-go-test-output.txt"
Copy-Item "results\api-test-results.md" "$root\evidence\reports\" -ErrorAction SilentlyContinue
Pop-Location
Write-Host "=== 2/2 UI tests (Playwright, 3 users) ==="
Push-Location "$root\ui-tests"
if (-not (Test-Path node_modules)) { npm install; npx playwright install chromium }
node run-all-users.js
Pop-Location
