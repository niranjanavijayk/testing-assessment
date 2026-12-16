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
Values from the automated run on 16-12-2026:

| ID | What I sent | What was saved (read-back) | Server should accept? | Verdict |
|---|---|---|---|---|
| BE-01 | Ravi Tester, 480, deposit true, 2026-12-10→15, Breakfast | All fields identical | Yes | PASS |
| BE-02 | totalprice -100 | totalprice -100 | No | FAIL (BUG-BE-01) |
| BE-03 | checkin 2026-12-20, checkout 2026-12-10 | Both dates as sent | No | FAIL (BUG-BE-02) |
| BE-04 | totalprice "abc" | totalprice null | No | FAIL (BUG-BE-03) |
