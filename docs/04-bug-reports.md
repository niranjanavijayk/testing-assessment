# Bug Reports

Environment (all): Chromium (Playwright) / Chrome, 16-12-2026. UI site https://www.saucedemo.com, API https://restful-booker.herokuapp.com.
Layer key: **UI** = screen, **API** = request/response contract, **Backend** = business rules / saved data.
Automatic screenshots: `evidence/ui-auto/<user>/<ID>-failed.png`. Manual screenshots: `evidence/ui-manual/`.

## Summary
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

---

## BUG-UI-01 – problem_user: all products show the same image
**Layer:** UI | **Severity:** Medium | **Priority:** Medium
**Steps:** 1. Open saucedemo.com 2. Log in as `problem_user` / `secret_sauce` 3. Look at the products page.
**Expected:** Each of the 6 products shows its own picture.
**Actual:** All products show the same (dog) image – automated check found 1 distinct image instead of 6.
**Evidence:** `evidence/ui-manual/BUG-02_dog_images.png`, `evidence/ui-auto/problem_user/UI-09-failed.png`

## BUG-UI-02 – problem_user: sorting does not order by price
**Layer:** UI | **Severity:** Medium | **Priority:** Medium
**Steps:** 1. Log in as `problem_user` 2. Choose "Price (low to high)".
**Expected:** Prices ascending: 7.99, 9.99, 15.99, 15.99, 29.99, 49.99.
**Actual:** Order after sorting: 29.99, 9.99, 15.99, 49.99, 7.99, 15.99 (not sorted).
**Evidence:** `evidence/ui-auto/problem_user/UI-04-failed.png`

## BUG-UI-03 – problem_user: last name text goes into the first name field
**Layer:** UI | **Severity:** High | **Priority:** High
**Steps:** 1. Log in as `problem_user` 2. Add item → Cart → Checkout 3. Type first name "Test", last name "User", postal code.
**Expected:** First name = "Test", last name = "User".
**Actual:** First name field shows "User" (overwritten by the last name text).
**Evidence:** `evidence/ui-manual/BUG-08_last_name.png`, `evidence/ui-auto/problem_user/UI-08-failed.png`

## BUG-UI-04 – error_user: sorting shows an error popup
**Layer:** UI | **Severity:** Medium | **Priority:** Medium
**Steps:** 1. Log in as `error_user` 2. Change the sort option.
**Expected:** Products are sorted, no popup.
**Actual:** Popup: "Sorting is broken! This error has been reported to Backtrace." and sorting does not work.
**Evidence:** `evidence/ui-auto/error_user/UI-04-failed.png`

## BUG-UI-05 – error_user: last name field stays empty, checkout blocked
**Layer:** UI | **Severity:** Critical | **Priority:** High
**Steps:** 1. Log in as `error_user` 2. Add item → Cart → Checkout 3. Type "Test", "User", "673101" 4. Continue.
**Expected:** All fields keep the text; checkout continues; "Thank you for your order" is shown.
**Actual:** Last name field stays empty, so the order cannot be completed.
**Evidence:** `evidence/ui-manual/BUG-09_last_name_error_user.png`, `evidence/ui-auto/error_user/UI-08-failed.png`

## BUG-API-01 – Wrong password / empty body on /auth returns 200 instead of 401
**Layer:** API | **Severity:** High | **Priority:** High
**Request:** `POST /auth` `{"username":"admin","password":"wrong-pass"}` (also `{}`)
**Expected:** `401 Unauthorized` (or 400), no token.
**Actual:** `200 OK` with body `{"reason":"Bad credentials"}`.
**Evidence:** `evidence/api-postman/API-02.png`; API-02 and API-03 in `api-test-results.md`.

## BUG-API-02 – DELETE returns 201 Created
**Layer:** API | **Severity:** Low | **Priority:** Low
**Request:** `DELETE /booking/{id}` with `Cookie: token=…`
**Expected:** `200 OK` or `204 No Content`.
**Actual:** `201 Created` (booking is deleted – next GET gives 404 – but "Created" is the wrong status).
**Evidence:** `evidence/api-postman/API-09.png`; API-09 in results.

## BUG-API-03 – Missing firstname returns 500
**Layer:** API | **Severity:** High | **Priority:** High
**Request:** `POST /booking` without `firstname`.
**Expected:** `400 Bad Request` with a clear message.
**Actual:** `500 Internal Server Error`.
**Evidence:** `evidence/api-postman/API-11.png`; API-11 in results.

## BUG-BE-01 – Negative price accepted and saved
**Layer:** Backend | **Severity:** High | **Priority:** High
**Steps:** `POST /booking` with `totalprice: -100`, then `GET /booking/{id}`.
**Expected:** `400`, nothing saved.
**Actual:** `200`; booking created and read-back shows `totalprice: -100`.
**Evidence:** `evidence/backend-postman/BE-02-readback.png`; BE-02 in results.

## BUG-BE-02 – Checkout before check-in accepted and saved
**Layer:** Backend | **Severity:** High | **Priority:** High
**Steps:** `POST /booking` with checkin 2026-12-20 and checkout 2026-12-10, then read back.
**Expected:** `400`, nothing saved.
**Actual:** `200`; saved with checkin 2026-12-20 and checkout 2026-12-10.
**Evidence:** `evidence/backend-postman/BE-03-readback.png`; BE-03 in results.

## BUG-BE-03 – Price "abc" accepted and saved as null
**Layer:** Backend | **Severity:** High | **Priority:** Medium
**Steps:** `POST /booking` with `totalprice: "abc"`, then read back.
**Expected:** `400` "price must be a number"; nothing saved.
**Actual:** `200`; booking created and `totalprice` saved as `null`.
**Evidence:** `evidence/backend-postman/BE-04-readback.png`; BE-04 in results.
