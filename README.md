# Backend, API & UI Testing – Task 1 Submission

**Name:** [Your Name]  **Date:** 16-12-2026  **Session:** Backend, API & UI Testing (Presenter: Swathy T S)
**Scope:** Task 1 only (UI + API + Backend testing). The Docker / CI-CD R&D task is not part of this submission.

I tested one flow at all three levels of the testing pyramid and wrote test cases, automated tests, reports and bug reports for each level.

| Layer | System under test | What was checked | Tool |
|---|---|---|---|
| **UI** | [SauceDemo](https://www.saucedemo.com) – `standard_user`, `problem_user`, `error_user` | login, sorting, cart, checkout, visuals | Playwright (TypeScript) |
| **API** | [Restful-Booker](https://restful-booker.herokuapp.com) | status codes, response body, auth, negative cases, speed | Go `net/http` tests + Postman |
| **Backend** | Restful-Booker (read back via API) | business rules and saved data | Go tests + Postman |

---

## 1. Repository structure
```
testing-assessment/
├── README.md                     ← this file
├── run-all.sh / run-all.ps1      ← run every test and save the reports
├── docs/
│   ├── 01-test-cases-ui.md       ← 10 UI test cases
│   ├── 02-test-cases-api.md      ← 15 API test cases
│   ├── 03-test-cases-backend.md  ← 4 backend test cases + saved-data notes
│   └── 04-bug-reports.md         ← 11 bug reports (UI / API / Backend)
├── ui-tests/                     ← Playwright suite (tests/shop.spec.ts), config, summary script
├── api-tests/                    ← Go tests: auth_test.go, booking_test.go, backend_test.go, helpers_test.go
│   └── results/                  ← generated api-test-results.md / .json
├── postman/                      ← Restful-Booker.postman_collection.json (16 requests: 13 tests + 3 read-backs)
└── evidence/
    ├── reports/                  ← Go output, results tables, Playwright report screenshots
    ├── ui-auto/<user>/           ← automatic screenshot of every UI test, for every user
    ├── ui-manual/                ← annotated screenshots for selected UI bugs
    ├── api-postman/              ← Postman screenshots (API-xx)
    └── backend-postman/          ← Postman screenshots (BE-xx incl. read-backs)
```

## 2. How to run

**Prerequisites:** Go 1.21+, Node.js 18+, Postman (optional), internet access.

```bash
# everything at once (Linux/macOS/Git Bash)         # Windows PowerShell: ./run-all.ps1
./run-all.sh

# or separately
cd api-tests && go test -v ./...                    # API + Backend
cd ui-tests  && npm install && npx playwright install chromium && npm run test:all   # UI, 3 users
npm run report:problem                              # open the Playwright HTML report (also :standard, :error)
```
Postman: *Import* `postman/Restful-Booker.postman_collection.json` → *Runner* → Run.

> **How to read results:** every automated test states what a *correct* system should do. **A failing test = the system under test has a bug.** `problem_user`, `error_user` and Restful-Booker contain bugs, so failures there are findings, not mistakes in the tests. `standard_user` is the control – it should pass everything.

## 3. Test design

### 3.1 UI (Playwright) – 10 cases × 3 users
Required set: 1 login, 1 sorting, 2 cart, 2 checkout, ≥3 negative. Delivered: **10 cases, 3 negative (UI-02, UI-03, UI-07)** + 2 extra checks (UI-09 images, UI-10 Add/Remove on every product).
| ID | Title | Type |
|---|---|---|
| UI-01 | Valid login opens products page | Positive |
| UI-02 | Wrong password shows error | Negative |
| UI-03 | Empty username shows error | Negative |
| UI-04 | Sort price low→high | Positive |
| UI-05 | Add two products – badge + cart | Positive |
| UI-06 | Remove product from cart | Positive |
| UI-07 | Checkout with empty form shows error | Negative |
| UI-08 | Complete checkout | Positive |
| UI-09 | Each product has its own image | Visual |
| UI-10 | Add/Remove and cart work for every product | Positive (passed for all users) |

Full steps/data/expected: [docs/01-test-cases-ui.md](docs/01-test-cases-ui.md). Matrix of results: `evidence/reports/ui-results.md`. Each test saves a screenshot to `evidence/ui-auto/<user>/`.

### 3.2 API (Go + Postman) – 15 cases
Covers the full flow *auth → create → read → update → delete → read again*, plus negatives (wrong password, empty body, missing token ×2, missing field, malformed JSON, unknown id), speed (< 3 s) and a secret-field leak check. Full table: [docs/02-test-cases-api.md](docs/02-test-cases-api.md).
Each Go test logs **Sent / Expected / Actual / Result** → `api-tests/results/api-test-results.md`.

### 3.3 Backend (Go + Postman) – 4 cases
Because the database is not visible, each booking is **read back** to compare *what was sent* with *what was saved*: normal round-trip, price `-100`, checkout before check-in, price `"abc"`. Full table: [docs/03-test-cases-backend.md](docs/03-test-cases-backend.md).

## 4. Results summary
| Layer | Tests | Passed | Failed (bugs) | Source |
|---|---|---|---|---|
| UI – standard_user | 10 | 10 | 0 | `evidence/reports/ui-results.md` |
| UI – problem_user | 10 | 7 | 3 | same |
| UI – error_user | 10 | 8 | 2 | same |
| API | 15 | 11 | 4 | `api-tests/results/api-test-results.md` |
| Backend | 4 | 1 | 3 | same |

Postman: 17 checks, 11 passed, 6 failed (the 6 failures are the bugs listed in section 5).

## 5. Bug reports (11)
Full reports with steps, expected vs actual, severity, priority and evidence: [docs/04-bug-reports.md](docs/04-bug-reports.md).

| Bug ID | Layer | Title | Severity |
|---|---|---|---|
| BUG-UI-01 | **UI** | problem_user: all products show the same image | Medium |
| BUG-UI-02 | **UI** | problem_user: sorting does not order by price | Medium |
| BUG-UI-03 | **UI** | problem_user: last name text goes into the first name field | High |
| BUG-UI-04 | **UI** | error_user: sorting shows an error popup | Medium |
| BUG-UI-05 | **UI** | error_user: last name field stays empty, checkout blocked | Critical |
| BUG-API-01 | **API** | Wrong password / empty body on `/auth` returns 200 instead of 401 | High |
| BUG-API-02 | **API** | DELETE returns 201 Created | Low |
| BUG-API-03 | **API** | Missing firstname returns 500 instead of 400 | High |
| BUG-BE-01 | **Backend** | Negative price accepted and saved | High |
| BUG-BE-02 | **Backend** | Checkout before check-in accepted and saved | High |
| BUG-BE-03 | **Backend** | Price "abc" accepted and saved as `null` | High |

## 6. Evidence index
| What | Where |
|---|---|
| Go test console output | `evidence/reports/api-go-test-output.txt`, `go-test-output.png` |
| API + backend result table (expected vs actual) | `api-tests/results/api-test-results.md` / `.json` |
| Playwright HTML reports (3 users) | `ui-tests/reports/<user>/index.html`, `evidence/reports/playwright-report-*.png` |
| UI pass/fail matrix | `evidence/reports/ui-results.md` |
| Screenshot of every UI test | `evidence/ui-auto/<user>/` |
| Postman API / backend screenshots | `evidence/api-postman/`, `evidence/backend-postman/` |

## 7. Approach & notes
- **Expected result first:** every test states the correct behaviour (from HTTP standards / normal shop behaviour) *before* sending, so a different result is clearly a bug.
- **Negative > positive:** most cases are negative or boundary checks, as taught in the session.
- **Clean-up:** the Go tests delete the bookings they create. Only made-up data is used; no real credentials beyond the public demo logins.
- **Limitations:** Restful-Booker and SauceDemo are public shared sites; other users' data may appear in `GET /booking`, and results could change if the site owners change behaviour.
- **Live demo:** I can demonstrate one bug live – e.g. BUG-BE-01: `POST /booking` with `totalprice: -100`, then `GET` shows `-100` was saved.

