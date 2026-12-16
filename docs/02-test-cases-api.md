# API Test Cases – Restful-Booker (https://restful-booker.herokuapp.com)

Login `admin / password123`. Made-up data only. Automated in Go (`api-tests/*_test.go`) and also in Postman (`postman/Restful-Booker.postman_collection.json`).
Each Go test records **Sent / Expected / Actual / Result** into [`api-tests/results/api-test-results.md`](../api-tests/results/api-test-results.md).

> **Reading the result:** a **FAIL means the server did not behave as a correct API should = bug found.**

| ID | Scenario | Type | Request | Expected status & result |
|---|---|---|---|---|
| API-01 | Valid login | Positive | `POST /auth` admin/password123 | 200 + token |
| API-02 | Wrong password | **Negative** | `POST /auth` admin/wrong | 401 (or 400/403), no token |
| API-03 | Empty body to login | **Negative** | `POST /auth` `{}` | 400/401, no token |
| API-04 | Create booking | Positive | `POST /booking` | 200 + bookingid |
| API-05 | Read booking | Positive | `GET /booking/{id}` | 200 + same data that was sent |
| API-06 | Update with token | Positive | `PUT /booking/{id}` + `Cookie: token=` | 200 + new name |
| API-07 | Update without token | **Negative** | `PUT` no cookie | 401/403 |
| API-08 | Delete without token | **Negative** | `DELETE` no cookie | 401/403 |
| API-09 | Delete with token | Positive | `DELETE` + cookie | 200 or 204 (not 201) |
| API-10 | Read deleted booking | Negative | `GET /booking/{id}` | 404 |
| API-11 | Create without firstname | **Negative** | `POST /booking` no firstname | 400 (never 500) |
| API-12 | Unknown id | **Negative** | `GET /booking/99999999` | 404 |
| API-13 | Malformed JSON | **Negative** | `POST /booking` broken JSON | 400 (never 500) |
| API-14 | Response time | Performance | `GET /booking` | 200 in < 3000 ms |
| API-15 | No secret fields leaked | Security | `POST /booking` | no password/token in response |

## How to run
```bash
cd api-tests
go test -v ./...                                  # creates results/api-test-results.md/.json
BASE_URL=http://localhost:3001 go test -v ./...   # optional: another host
```
Postman: *Import* the collection → *Runner* → Run. Screenshot the Runner summary and each request.
