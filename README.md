# Backend, API and UI Testing Assessment

**Assessment date:** 16 December 2026

Testing of the [SauceDemo](https://www.saucedemo.com) web shop and the [Restful-Booker](https://restful-booker.herokuapp.com) API at three levels: UI, API and backend. The repository holds the test cases, automated tests, Postman collection, results, bug reports and screenshot evidence.

## Contents

1. [Summary](#summary)
2. [Scope and approach](#scope-and-approach)
3. [UI testing](#ui-testing)
4. [API testing](#api-testing)
5. [Backend testing](#backend-testing)
6. [Defects](#defects)
7. [How to run](#how-to-run)
8. [Repository layout](#repository-layout)
9. [Limitations](#limitations)

## Summary

| Level | Checks | Passed | Failed |
|---|---:|---:|---:|
| UI: `standard_user` (control) | 10 | 10 | 0 |
| UI: `problem_user` | 10 | 7 | 3 |
| UI: `error_user` | 10 | 7 | 3 |
| API | 15 | 11 | 4 |
| Backend | 4 | 1 | 3 |

**11 defects documented:** 5 UI, 3 API and 3 Backend.

**Key findings**

- The server accepts and saves invalid bookings: a negative price, checkout before check-in and a text price.
- A booking without `firstname` crashes the request with `500`.
- Failed logins return `200 OK` instead of an error status.
- `error_user` cannot complete checkout because the last name field stays empty.

## Scope and approach

| Level | What was checked | Tools |
|---|---|---|
| UI | Login, sorting, cart, checkout, product images | Playwright (TypeScript, Chromium), manual checks |
| API | Authentication, booking create/read/update/delete, permissions, bad input, response time | Go `net/http`, Postman |
| Backend | Validation rules and saved data, checked by reading each booking back | Go tests, Postman |

A test **fails** when the application does not behave as expected. Positive and negative scenarios are both covered.

## UI testing

10 test cases, each run as three users. Details: [UI test cases](docs/01-test-cases-ui.md). Required set: 1 login (UI-01), 1 sorting (UI-04), 2 cart (UI-05, UI-06), 2 checkout (UI-07, UI-08). Negative tests: UI-02, UI-03, UI-07.

### Results

| ID | Test | standard_user | problem_user | error_user |
|---|---|---|---|---|
| UI-01 | Valid login opens the products page | ✅ PASS | ✅ PASS | ✅ PASS |
| UI-02 | Wrong password shows an error and stays on login (negative) | ✅ PASS | ✅ PASS | ❌ FAIL |
| UI-03 | Empty username shows "Username is required" (negative) | ✅ PASS | ✅ PASS | ✅ PASS |
| UI-04 | Sort by price low to high orders products correctly | ✅ PASS | ❌ FAIL | ❌ FAIL |
| UI-05 | Adding two products updates the badge and cart | ✅ PASS | ✅ PASS | ✅ PASS |
| UI-06 | Removing a product from the cart empties it | ✅ PASS | ✅ PASS | ✅ PASS |
| UI-07 | Checkout with empty form shows "First Name is required" (negative) | ✅ PASS | ✅ PASS | ✅ PASS |
| UI-08 | Complete checkout shows the order confirmation | ✅ PASS | ❌ FAIL | ❌ FAIL |
| UI-09 | Every product shows its own image (visual) | ✅ PASS | ❌ FAIL | ✅ PASS |
| UI-10 | Add to cart and Remove work for every product (badge, cart page) | ✅ PASS | ✅ PASS | ✅ PASS |

> **Note on UI-02 (`error_user`):** this failure was a 30 s timeout in the `afterEach` hook of the test run, not a failed assertion, so it is not counted as a defect. An earlier run the same day passed it (see the report screenshot below).

### Playwright reports

<table>
<tr>
<td width="50%" valign="top"><a href="evidence/reports/playwright-report-standard.png"><img src="evidence/reports/playwright-report-standard.png" alt="standard_user: 10 passed"></a><br><sub>standard_user: 10 passed</sub></td>
<td width="50%" valign="top"><a href="evidence/reports/playwright-report-problem.png"><img src="evidence/reports/playwright-report-problem.png" alt="problem_user: 7 passed, 3 failed"></a><br><sub>problem_user: 7 passed, 3 failed</sub></td>
</tr>
<tr>
<td width="50%" valign="top"><a href="evidence/reports/playwright-report-error.png"><img src="evidence/reports/playwright-report-error.png" alt="error_user, earlier run: 8 passed, 2 failed"></a><br><sub>error_user, earlier run: 8 passed, 2 failed</sub></td>
</tr>
</table>

### Expected behaviour (`standard_user`)

<table>
<tr>
<td width="50%" valign="top"><a href="evidence/ui-manual/TC-UI-01_standard_user.png"><img src="evidence/ui-manual/TC-UI-01_standard_user.png" alt="Wrong password is rejected"></a><br><sub>Wrong password is rejected</sub></td>
<td width="50%" valign="top"><a href="evidence/ui-manual/TC-UI-02_standard_user.png"><img src="evidence/ui-manual/TC-UI-02_standard_user.png" alt="Product sorting works"></a><br><sub>Product sorting works</sub></td>
</tr>
<tr>
<td width="50%" valign="top"><a href="evidence/ui-manual/TC-UI-03_standard_user.png"><img src="evidence/ui-manual/TC-UI-03_standard_user.png" alt="Products listed in the cart"></a><br><sub>Products listed in the cart</sub></td>
<td width="50%" valign="top"><a href="evidence/ui-manual/TC-UI-06_standard_user.png"><img src="evidence/ui-manual/TC-UI-06_standard_user.png" alt="Checkout blocks a missing last name"></a><br><sub>Checkout blocks a missing last name</sub></td>
</tr>
<tr>
<td width="50%" valign="top"><a href="evidence/ui-manual/TC-UI-05_standard_user.png"><img src="evidence/ui-manual/TC-UI-05_standard_user.png" alt="Checkout overview"></a><br><sub>Checkout overview</sub></td>
<td width="50%" valign="top"><a href="evidence/ui-manual/TC-UI-05_standard_user_done.png"><img src="evidence/ui-manual/TC-UI-05_standard_user_done.png" alt="Order completed"></a><br><sub>Order completed</sub></td>
</tr>
</table>

### Defects found

<table>
<tr>
<td width="50%" valign="top"><a href="evidence/ui-manual/BUG-02_dog_images.png"><img src="evidence/ui-manual/BUG-02_dog_images.png" alt="BUG-UI-01: every product shows the same image"></a><br><sub>BUG-UI-01: every product shows the same image</sub></td>
<td width="50%" valign="top"><a href="evidence/ui-auto/problem_user/UI-04-failed.png"><img src="evidence/ui-auto/problem_user/UI-04-failed.png" alt="BUG-UI-02: products not sorted by price"></a><br><sub>BUG-UI-02: products not sorted by price</sub></td>
</tr>
<tr>
<td width="50%" valign="top"><a href="evidence/ui-manual/BUG-08_last_name.png"><img src="evidence/ui-manual/BUG-08_last_name.png" alt="BUG-UI-03: last name typing goes to the wrong field"></a><br><sub>BUG-UI-03: last name typing goes to the wrong field</sub></td>
<td width="50%" valign="top"><a href="evidence/ui-manual/TC-UI-02_error_user.png"><img src="evidence/ui-manual/TC-UI-02_error_user.png" alt="BUG-UI-04: sorting shows an error popup"></a><br><sub>BUG-UI-04: sorting shows an error popup</sub></td>
</tr>
<tr>
<td width="50%" valign="top"><a href="evidence/ui-manual/BUG-09_last_name_error_user.png"><img src="evidence/ui-manual/BUG-09_last_name_error_user.png" alt="BUG-UI-05: last name field stays empty"></a><br><sub>BUG-UI-05: last name field stays empty</sub></td>
</tr>
</table>

> File names of manual screenshots use their own numbering from the manual run; the captions give the matching bug ID.

## API testing

Details: [API test cases](docs/02-test-cases-api.md) · [full results with data sent and responses](evidence/reports/api-test-results.md) · [raw Go test output](evidence/reports/api-go-test-output.txt)

### Results: expected vs actual

| ID | Test | Expected | Actual | Result |
|---|---|---|---|---|
| API-01 | POST /auth with valid credentials | 200 + non-empty token | 200 | ✅ PASS |
| API-02 | POST /auth with wrong password (negative) | 401 (or 400/403) and NO token | 200 | ❌ FAIL (bug) |
| API-03 | POST /auth with empty JSON body (negative) | 400/401 and NO token | 200 | ❌ FAIL (bug) |
| API-04 | POST /booking creates a booking | 200 + bookingid | 200 | ✅ PASS |
| API-05 | GET /booking/{id} returns the data that was sent | 200 + same firstname, lastname, price | 200 | ✅ PASS |
| API-06 | PUT /booking/{id} with token updates the name | 200 + firstname Meera | 200 | ✅ PASS |
| API-07 | PUT /booking/{id} WITHOUT token (negative) | 401 or 403 | 403 Forbidden | ✅ PASS |
| API-08 | DELETE /booking/{id} WITHOUT token (negative) | 401 or 403 | 403 Forbidden | ✅ PASS |
| API-09 | DELETE /booking/{id} with token | 200 or 204 (201 means 'Created' = wrong) | 201 Created | ❌ FAIL (bug) |
| API-10 | GET deleted booking is gone | 404 | 404 Not Found | ✅ PASS |
| API-11 | POST /booking without firstname (negative) | 400 (client error), never 500 | 500 Internal Server Error | ❌ FAIL (bug) |
| API-12 | GET /booking/99999999 unknown id (negative) | 404 | 404 Not Found | ✅ PASS |
| API-13 | POST /booking with broken JSON (negative) | 400, never 500 | 400 Bad Request | ✅ PASS |
| API-14 | GET /booking answers in a reasonable time | 200 in under 3000 ms | 200 | ✅ PASS |
| API-15 | Create response has no secret fields | no password/token field in body | 200 | ✅ PASS |

### Evidence: successful flow

<table>
<tr>
<td width="50%" valign="top"><a href="evidence/api-postman/API-01.png"><img src="evidence/api-postman/API-01.png" alt="API-01: login returns a token"></a><br><sub>API-01: login returns a token</sub></td>
<td width="50%" valign="top"><a href="evidence/api-postman/API-04.png"><img src="evidence/api-postman/API-04.png" alt="API-04: booking created"></a><br><sub>API-04: booking created</sub></td>
</tr>
<tr>
<td width="50%" valign="top"><a href="evidence/api-postman/API-05.png"><img src="evidence/api-postman/API-05.png" alt="API-05: booking read back"></a><br><sub>API-05: booking read back</sub></td>
<td width="50%" valign="top"><a href="evidence/api-postman/API-06.png"><img src="evidence/api-postman/API-06.png" alt="API-06: booking updated with token"></a><br><sub>API-06: booking updated with token</sub></td>
</tr>
<tr>
<td width="50%" valign="top"><a href="evidence/api-postman/API-10.png"><img src="evidence/api-postman/API-10.png" alt="API-10: deleted booking returns 404"></a><br><sub>API-10: deleted booking returns 404</sub></td>
</tr>
</table>

### Evidence: permissions

<table>
<tr>
<td width="50%" valign="top"><a href="evidence/api-postman/API-07.png"><img src="evidence/api-postman/API-07.png" alt="API-07: update without token returns 403"></a><br><sub>API-07: update without token returns 403</sub></td>
<td width="50%" valign="top"><a href="evidence/api-postman/API-08.png"><img src="evidence/api-postman/API-08.png" alt="API-08: delete without token returns 403"></a><br><sub>API-08: delete without token returns 403</sub></td>
</tr>
</table>

### Evidence: defects

<table>
<tr>
<td width="50%" valign="top"><a href="evidence/api-postman/API-02.png"><img src="evidence/api-postman/API-02.png" alt="BUG-API-01: wrong password returns 200"></a><br><sub>BUG-API-01: wrong password returns 200</sub></td>
<td width="50%" valign="top"><a href="evidence/api-postman/API-09.png"><img src="evidence/api-postman/API-09.png" alt="BUG-API-02: delete returns 201 Created"></a><br><sub>BUG-API-02: delete returns 201 Created</sub></td>
</tr>
<tr>
<td width="50%" valign="top"><a href="evidence/api-postman/API-11.png"><img src="evidence/api-postman/API-11.png" alt="BUG-API-03: missing firstname returns 500"></a><br><sub>BUG-API-03: missing firstname returns 500</sub></td>
</tr>
</table>

### Postman collection runner

<table>
<tr>
<td width="50%" valign="top"><a href="evidence/api-postman/postman-runner-1.png"><img src="evidence/api-postman/postman-runner-1.png" alt="Runner results, part 1"></a><br><sub>Runner results, part 1</sub></td>
<td width="50%" valign="top"><a href="evidence/api-postman/postman-runner-2.png"><img src="evidence/api-postman/postman-runner-2.png" alt="Runner results, part 2"></a><br><sub>Runner results, part 2</sub></td>
</tr>
</table>

## Backend testing

The database is not accessible, so each booking is created and then read back with `GET /booking/{id}`. Details: [backend test cases](docs/03-test-cases-backend.md).

| ID | What was sent | What was saved | Should be accepted? | Result |
|---|---|---|---|---|
| BE-01 | Valid booking (price 480, 10 to 15 Dec 2026) | Identical to input | Yes | ✅ PASS |
| BE-02 | `totalprice: -100` | `-100` | No | ❌ FAIL |
| BE-03 | Check-in 20 Dec, checkout 10 Dec 2026 | Both dates as sent | No | ❌ FAIL |
| BE-04 | `totalprice: "abc"` | `totalprice: null` | No | ❌ FAIL |

The values above are from the automated Go run. The Postman screenshots below are separate manual runs.

### Request and read-back evidence

<table>
<tr>
<td width="50%" valign="top"><a href="evidence/backend-postman/BE-01.png"><img src="evidence/backend-postman/BE-01.png" alt="BE-01 request: Valid booking"></a><br><sub>BE-01 request: Valid booking</sub></td>
<td width="50%" valign="top"><a href="evidence/backend-postman/BE-01-readback.png"><img src="evidence/backend-postman/BE-01-readback.png" alt="BE-01 read-back: what was saved"></a><br><sub>BE-01 read-back: what was saved</sub></td>
</tr>
<tr>
<td width="50%" valign="top"><a href="evidence/backend-postman/BE-02.png"><img src="evidence/backend-postman/BE-02.png" alt="BE-02 request: Negative price"></a><br><sub>BE-02 request: Negative price</sub></td>
<td width="50%" valign="top"><a href="evidence/backend-postman/BE-02-readback.png"><img src="evidence/backend-postman/BE-02-readback.png" alt="BE-02 read-back: what was saved"></a><br><sub>BE-02 read-back: what was saved</sub></td>
</tr>
<tr>
<td width="50%" valign="top"><a href="evidence/backend-postman/BE-03.png"><img src="evidence/backend-postman/BE-03.png" alt="BE-03 request: Checkout before check-in"></a><br><sub>BE-03 request: Checkout before check-in</sub></td>
<td width="50%" valign="top"><a href="evidence/backend-postman/BE-03-readback.png"><img src="evidence/backend-postman/BE-03-readback.png" alt="BE-03 read-back: what was saved"></a><br><sub>BE-03 read-back: what was saved</sub></td>
</tr>
<tr>
<td width="50%" valign="top"><a href="evidence/backend-postman/BE-04.png"><img src="evidence/backend-postman/BE-04.png" alt="BE-04 request: Text price"></a><br><sub>BE-04 request: Text price</sub></td>
<td width="50%" valign="top"><a href="evidence/backend-postman/BE-04-readback.png"><img src="evidence/backend-postman/BE-04-readback.png" alt="BE-04 read-back: what was saved"></a><br><sub>BE-04 read-back: what was saved</sub></td>
</tr>
</table>

### Postman runner

<table>
<tr>
<td width="50%" valign="top"><a href="evidence/backend-postman/run_1.png"><img src="evidence/backend-postman/run_1.png" alt="Backend run, part 1"></a><br><sub>Backend run, part 1</sub></td>
<td width="50%" valign="top"><a href="evidence/backend-postman/run_2.png"><img src="evidence/backend-postman/run_2.png" alt="Backend run, part 2"></a><br><sub>Backend run, part 2</sub></td>
</tr>
</table>

## Defects

| Bug ID | Layer | Title | Severity | Priority | Found by |
|---|---|---|---|---|---|
| BUG-UI-01 | UI | problem_user: all products show the same image | Medium | Medium | UI-09 |
| BUG-UI-02 | UI | problem_user: sorting does not order by price | Medium | Medium | UI-04 |
| BUG-UI-03 | UI | problem_user: last name text goes into the first name field | High | High | UI-08 |
| BUG-UI-04 | UI | error_user: sorting shows an error popup | Medium | Medium | UI-04 |
| BUG-UI-05 | UI | error_user: last name field stays empty, checkout blocked | Critical | High | UI-08 |
| BUG-API-01 | API | Wrong password / empty body on `/auth` returns 200 instead of 401 | High | High | API-02, API-03 |
| BUG-API-02 | API | DELETE returns 201 Created instead of 200/204 | Low | Low | API-09 |
| BUG-API-03 | API | Missing firstname returns 500 instead of 400 | High | High | API-11 |
| BUG-BE-01 | Backend | Negative price (-100) accepted and saved | High | High | BE-02 |
| BUG-BE-02 | Backend | Checkout before check-in accepted and saved | High | High | BE-03 |
| BUG-BE-03 | Backend | Price "abc" accepted and saved as `null` | High | Medium | BE-04 |

Steps to reproduce, expected and actual results, severity and priority are in the [bug reports](docs/04-bug-reports.md).

## How to run

**Prerequisites:** Go 1.21+, Node.js 18+, internet access. Postman is optional.

```bash
git clone https://github.com/niranjanavijayk/testing-assessment.git
cd testing-assessment
```

**Everything**

```bash
./run-all.sh        # Linux, macOS, Git Bash
.\run-all.ps1       # Windows PowerShell
```

**UI tests only**

```bash
cd ui-tests
npm install
npx playwright install chromium
npm run test:all
npm run report:problem    # also report:standard, report:error
```

**API and backend tests only**

```bash
cd api-tests
go test -v ./...
```

Some tests fail on purpose because they detect real defects.

**Postman:** import `postman/Restful-Booker.postman_collection.json` and start the Collection Runner.

## Repository layout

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

## Limitations


- SauceDemo and Restful-Booker are public shared demo services; their behavior and availability may change.
- The Restful-Booker database is not directly accessible. Backend persistence checks use API create and read-back operations.
- `standard_user` is used as the UI control profile; the other profiles expose demo application issues.
- Test data is synthetic. No private customer data is used.
