# Backend, API, and UI Testing Assessment

**Name:** Niranjana Vijay K  
**Assessment date:** 16 December 2026  

This repository documents the test design, manual and automated execution, results, and defects identified while testing the SauceDemo web application and the Restful-Booker API.

## Assessment Scope

| Test layer | Application / target | Tools | Coverage |
|---|---|---|---|
| UI | [SauceDemo](https://www.saucedemo.com) | Playwright, TypeScript, Chromium; manual browser checks | Login, sorting, cart, checkout, product images, and product actions |
| API | [Restful-Booker](https://restful-booker.herokuapp.com) | Go `net/http`, Postman | Authentication, booking CRUD, authorization, input validation, response time, and response data |
| Backend | Restful-Booker booking data | Go tests, Postman | Create/read-back comparisons and validation of persisted booking data |

Testing includes positive, negative, and boundary scenarios. Findings are recorded as defects when the actual behavior differs from the expected behavior.

## Results at a Glance

### Playwright UI results

Each of the 10 UI cases was run against three SauceDemo user profiles.

| User profile | Passed | Failed | Summary |
|---|---:|---:|---|
| `standard_user` | 10 | 0 | All checks passed |
| `problem_user` | 7 | 3 | Sorting, checkout, and product image findings |
| `error_user` | 8 | 2 | Sorting and checkout findings |

The failures for `problem_user` and `error_user` reproduce behavior specific to those demo profiles. See the [complete UI results matrix](evidence/reports/ui-results.md).

### Go API and backend results

The combined Go report contains **19 checks: 12 passed and 7 failed**. This includes 15 API checks and 4 backend checks; the backend results were 1 passed and 3 failed. See the [detailed API and backend results](evidence/reports/api-test-results.md).

### Defects documented

The assessment documents **11 findings**: 5 UI, 3 API, and 3 backend defects. Reproduction steps, expected and actual behavior, severity, priority, and evidence references are in [docs/04-bug-reports.md](docs/04-bug-reports.md).

## Running the Tests

### Prerequisites

- Go 1.21 or later
- Node.js 18 or later
- Internet access to the public demo applications
- Postman (optional; for manual collection execution)

### Run the complete automated assessment

From the repository root, run the script for your shell. The script runs the Go API/backend tests and then runs the Playwright UI tests for all three user profiles.

**Windows PowerShell**

```powershell
.\run-all.ps1
```

**Linux, macOS, or Git Bash**

```bash
./run-all.sh
```

The UI runner prints a separate Playwright run for each profile (`standard_user`, `problem_user`, and `error_user`), then generates the consolidated results matrix at `evidence/reports/ui-results.md`. Test screenshots are saved under `evidence/ui-auto/<user>/`.

### Run only the Playwright UI tests

```bash
cd ui-tests
npm install
npx playwright install chromium
npm run test:all
```

To open an individual HTML report:

```bash
npm run report:standard
npm run report:problem
npm run report:error
```

### Run only the Go API and backend tests

```bash
cd api-tests
go test -v ./...
```

### Run the Postman collection

1. Import `postman/Restful-Booker.postman_collection.json` into Postman.
2. Open the collection runner and run the requests.
3. Review the response status, response body, and assertion results.

## Selected Evidence

The repository contains per-test UI screenshots and individual Postman request evidence. The README shows a small selection; see the linked evidence folders and reports for the full set.

| Evidence | Description |
|---|---|
| ![Playwright standard-user report showing all ten tests passed](evidence/reports/playwright-report-standard.png) | **Playwright report — standard user:** The HTML report shows all 10 UI tests passing for the control profile. The terminal command to run all three profiles is `npm run test:all` from `ui-tests/`; use `.\run-all.ps1` at the repository root to run UI and Go tests together. |
| ![SauceDemo problem-user product image issue](evidence/ui-auto/problem_user/UI-09-failed.png) | **UI finding — product images:** The automated visual check found that `problem_user` does not display a distinct image for every product. |
| ![Postman API collection run results](evidence/api-postman/postman-runner-1.png) | **Postman run — API and backend:** Collection runner evidence showing the request checks and their results. |

## Test Design and Reports

- [UI test cases](docs/01-test-cases-ui.md)
- [API test cases](docs/02-test-cases-api.md)
- [Backend test cases](docs/03-test-cases-backend.md)
- [Bug reports](docs/04-bug-reports.md)
- [UI results matrix](evidence/reports/ui-results.md)
- [API and backend results](evidence/reports/api-test-results.md)

## Repository Layout

```text
.
├── README.md
├── run-all.ps1                         # Run Go and Playwright tests on Windows
├── run-all.sh                          # Run Go and Playwright tests on Unix-like shells
├── docs/                               # Test cases and defect reports
├── ui-tests/                           # Playwright tests, configuration, and scripts
├── api-tests/                          # Go API and backend tests
├── postman/                            # Restful-Booker Postman collection
└── evidence/
    ├── reports/                        # Result summaries and report screenshots
    ├── ui-auto/                        # Automated UI screenshots by user profile
    ├── ui-manual/                      # Selected manual UI evidence
    ├── api-postman/                    # API request and runner screenshots
    └── backend-postman/                # Backend request and read-back screenshots
```

## Notes and Limitations

- SauceDemo and Restful-Booker are public shared demo services; their behavior and availability may change.
- The Restful-Booker database is not directly accessible. Backend persistence checks use API create and read-back operations.
- `standard_user` is used as the UI control profile; the other profiles expose demo application issues.
- Test data is synthetic. No private customer data is used.
