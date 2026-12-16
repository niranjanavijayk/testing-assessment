# Quality Assurance Testing Portfolio

**Author:** Niranjana Vijay K  
**Project:** Backend, API, and UI Testing Assessment  
**Assessment date:** 16 December 2026  
**Scope:** Manual and automated testing across UI, API, and backend layers

This repository contains a complete quality assurance assessment of two public demonstration applications:

| Layer | Application | Testing approach |
|---|---|---|
| UI | [SauceDemo](https://www.saucedemo.com) | Manual test execution and Playwright automation |
| API | [Restful-Booker](https://restful-booker.herokuapp.com) | Go API tests and Postman collections |
| Backend | Restful-Booker persisted booking data | API read-back validation with Go and Postman |

The objective was to validate positive flows, negative scenarios, data persistence, response codes, security checks, performance, and user-facing behavior.

---

## Assessment Summary

| Area | Result |
|---|---:|
| UI test cases | 10 per user across 3 user profiles |
| API test cases | 15 |
| Backend test cases | 4 |
| UI defects documented | 5 |
| API defects documented | 3 |
| Backend defects documented | 3 |
| Total documented defects | 11 |

### UI results

| SauceDemo user profile | Passed | Failed | Finding |
|---|---:|---:|---|
| `standard_user` | 10 | 0 | Control profile; all tests passed |
| `problem_user` | 7 | 3 | Sorting, checkout, and product image defects |
| `error_user` | 8 | 2 | Sorting and checkout defects |

The detailed matrix is available in [evidence/reports/ui-results.md](evidence/reports/ui-results.md).

### API and backend results

The Go test run contains 19 API/backend results: 12 passed and 7 failed. The four backend checks are included in this run: 1 passed and 3 failed. The API subset includes 15 checks: 11 passed and 4 failed.

The complete expected-versus-actual report is available in [evidence/reports/api-test-results.md](evidence/reports/api-test-results.md).

---

## Testing Approach

1. **Test planning:** Test cases were defined with clear prerequisites, test data, steps, and expected outcomes.
2. **Positive testing:** Confirmed that valid login, cart, checkout, booking, update, and deletion flows work.
3. **Negative testing:** Checked wrong credentials, missing fields, malformed JSON, unauthorized requests, empty forms, and unknown IDs.
4. **Boundary testing:** Tested invalid prices and illogical check-in/check-out dates.
5. **Data persistence:** Read created or updated bookings back from the API to verify saved values.
6. **Evidence capture:** Captured Playwright screenshots, Postman responses, automated reports, and defect-specific screenshots.
7. **Defect reporting:** Documented reproduction steps, actual and expected behavior, evidence, severity, and priority.

---

## Repository Structure

```text
.
├── README.md
├── run-all.ps1                 # Windows test runner
├── run-all.sh                  # Linux/macOS/Git Bash test runner
├── docs/
│   ├── 01-test-cases-ui.md
│   ├── 02-test-cases-api.md
│   ├── 03-test-cases-backend.md
│   └── 04-bug-reports.md
├── ui-tests/                   # Playwright TypeScript tests
├── api-tests/                  # Go API and backend tests
├── postman/                    # Postman collection
└── evidence/
    ├── reports/                # Consolidated and generated reports
    ├── ui-auto/                # Screenshot from each UI test
    ├── ui-manual/              # Manual defect evidence
    ├── api-postman/            # API request and response evidence
    └── backend-postman/        # Backend read-back evidence
```

---

## UI Testing

### Tool and coverage

- **Tool:** Playwright with TypeScript
- **Browser:** Chromium
- **Profiles:** `standard_user`, `problem_user`, and `error_user`
- **Coverage:** Login, sorting, cart operations, checkout, product images, and button behavior

The Playwright tests execute all 10 cases for each of the three profiles. Screenshots are captured after every test so pass and fail states can be reviewed independently.

### UI evidence

| Screenshot | Caption and description |
|---|---|
| ![Standard user passed checkout](evidence/ui-auto/standard_user/UI-08-passed.png) | **Control profile checkout passed:** The `standard_user` profile completed checkout and reached the order confirmation page. |
| ![Problem user dog images](evidence/ui-manual/BUG-02_dog_images.png) | **Defect evidence:** The `problem_user` profile displayed incorrect or repeated product imagery instead of each product's own image. |
| ![Error user sorting failure](evidence/ui-auto/error_user/UI-04-failed.png) | **Sorting defect:** The `error_user` profile failed the price sorting check and triggered the SauceDemo sorting error. |
| ![Error user checkout failure](evidence/ui-auto/error_user/UI-08-failed.png) | **Checkout defect:** The `error_user` profile could not complete checkout because the last-name field behavior prevented valid form submission. |

The full test design is documented in [docs/01-test-cases-ui.md](docs/01-test-cases-ui.md), and the per-profile matrix is in [evidence/reports/ui-results.md](evidence/reports/ui-results.md).

---

## API Testing

### Tool and coverage

- **Tools:** Go `net/http` tests and Postman
- **Coverage:** Authentication, create/read/update/delete operations, unauthorized access, malformed JSON, unknown IDs, missing fields, response time, and secret-field exposure

The Go tests record the sent request, expected result, actual result, and final verdict. The Postman collection provides manually reviewable request and response evidence.

### API evidence

| Screenshot | Caption and description |
|---|---|
| ![Wrong password authentication defect](evidence/api-postman/API-02.png) | **Authentication defect:** A login attempt with the wrong password returned HTTP 200 rather than the expected unauthorized/client-error response. |
| ![Delete status defect](evidence/api-postman/API-09.png) | **DELETE response defect:** A successful deletion returned HTTP 201, even though deletion normally should return HTTP 200 or 204. |
| ![Missing firstname defect](evidence/api-postman/API-11.png) | **Input-validation defect:** Creating a booking without `firstname` produced HTTP 500 instead of a clear HTTP 400 client-error response. |
| ![Postman collection runner](evidence/api-postman/postman-runner-1.png) | **Postman runner:** Collection execution summary for the API scenarios and their pass/fail statuses. |

The test cases are in [docs/02-test-cases-api.md](docs/02-test-cases-api.md). The detailed expected-versus-actual report is in [evidence/reports/api-test-results.md](evidence/reports/api-test-results.md).

---

## Backend Testing

Backend validation used API read-back rather than direct database access:

1. Create a booking.
2. Request the booking by ID.
3. Compare every saved field with the value originally sent.
4. Verify that invalid records are rejected and not persisted.

| Screenshot | Caption and description |
|---|---|
| ![Negative price read-back](evidence/backend-postman/BE-02-readback.png) | **Negative-price defect:** A booking submitted with `totalprice: -100` was created and read back with the invalid negative value still saved. |
| ![Invalid date read-back](evidence/backend-postman/BE-03-readback.png) | **Invalid-date defect:** A booking with checkout before check-in was created and persisted without date-range validation. |
| ![Text price read-back](evidence/backend-postman/B4_read.png) | **Invalid-type defect:** A text price value was accepted and stored as `null` rather than rejected by the API. |
| ![Backend runner evidence](evidence/backend-postman/run_1.png) | **Backend test run:** Postman evidence for backend validation and read-back scenarios. |

The backend test design is available in [docs/03-test-cases-backend.md](docs/03-test-cases-backend.md).

---

## Defect Summary

All defects, with reproduction steps and evidence references, are documented in [docs/04-bug-reports.md](docs/04-bug-reports.md).

| ID | Layer | Defect | Severity |
|---|---|---|---|
| BUG-UI-01 | UI | `problem_user` received the same image for multiple products | Medium |
| BUG-UI-02 | UI | `problem_user` sorting did not return ascending prices | Medium |
| BUG-UI-03 | UI | `problem_user` misdirected last-name input into the first-name field | High |
| BUG-UI-04 | UI | `error_user` sorting triggered an error popup | Medium |
| BUG-UI-05 | UI | `error_user` checkout blocked by last-name field behavior | Critical |
| BUG-API-01 | API | Invalid authentication requests returned HTTP 200 | High |
| BUG-API-02 | API | DELETE returned HTTP 201 instead of 200/204 | Low |
| BUG-API-03 | API | Missing `firstname` returned HTTP 500 instead of 400 | High |
| BUG-BE-01 | Backend | Negative booking price was accepted and saved | High |
| BUG-BE-02 | Backend | Checkout before check-in was accepted and saved | High |
| BUG-BE-03 | Backend | Text price was accepted and saved as `null` | High |

---

## How to Run the Tests

### Prerequisites

- Go 1.21 or newer
- Node.js 18 or newer
- Internet access
- Postman, optional for manual API and backend execution

### Run everything on Windows

```powershell
.\run-all.ps1
```

### Run everything on Linux, macOS, or Git Bash

```bash
./run-all.sh
```

### Run API and backend tests only

```bash
cd api-tests
go test -v ./...
```

### Run UI tests only

```bash
cd ui-tests
npm install
npx playwright install chromium
npm run test:all
```

Open a Playwright report:

```bash
npm run report:standard
npm run report:problem
npm run report:error
```

### Run with Postman

1. Import `postman/Restful-Booker.postman_collection.json`.
2. Open the Postman Collection Runner.
3. Run the collection.
4. Review request bodies, response bodies, response statuses, and assertions.

---

## Interpretation of Results

A failed automated test represents a mismatch between expected application behavior and the actual result. It does not necessarily mean that the test implementation is incorrect.

- `standard_user` is the expected control profile.
- `problem_user` and `error_user` intentionally expose behavior defects.
- Restful-Booker defects are public-demo API/backend findings.

---

## Evidence and Reports

- [API and backend result table](evidence/reports/api-test-results.md)
- [UI pass/fail matrix](evidence/reports/ui-results.md)
- [Playwright report evidence](evidence/reports/)
- [API Postman evidence](evidence/api-postman/)
- [Backend Postman evidence](evidence/backend-postman/)
- [UI automated screenshots](evidence/ui-auto/)
- [Manual UI defect screenshots](evidence/ui-manual/)

## Limitations

- Both applications are public, shared demo environments.
- Public data and service behavior may change over time.
- The backend database is not directly accessible, so persistence was verified through create/read API operations.
- Only non-sensitive, made-up test data was used.
