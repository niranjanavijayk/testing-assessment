# Backend Test Cases – Business rules & saved data (Restful-Booker)

The database cannot be seen, so every booking is **read back** with `GET /booking/{id}` to see what was really stored.
Automated in `api-tests/backend_test.go`; results in `api-tests/results/api-test-results.md` (layer = Backend).

| ID | Scenario | Data sent | Should the server accept? | Expected |
|---|---|---|---|---|
| BE-01 | Normal booking round-trip | Ravi Tester, 480, deposit true, 2026-12-10→15, Breakfast | Yes | Every saved field equals what was sent |
| BE-02 | Negative price | `totalprice: -100` | **No** | 400, nothing saved |
| BE-03 | Checkout before check-in | checkin 2026-12-20, checkout 2026-12-10 | **No** | 400, nothing saved |
| BE-04 | Price is text | `totalprice: "abc"` | **No** | 400 (not 500), nothing saved |

## Notes per booking
The test output prints sent / saved values in the *Actual* column automatically. Copy them into this table after your run:

| ID | What I sent | What was saved (read-back) | Server should accept? | Verdict |
|---|---|---|---|---|
| BE-01 | | | Yes | |
| BE-02 | | | No | |
| BE-03 | | | No | |
| BE-04 | | | No | |
