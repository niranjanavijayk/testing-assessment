# API & Backend Test Results

Run at: 2026-12-16 16:19:09  
Target: https://restful-booker.herokuapp.com  
Total: 19 | Passed: 12 | Failed (bugs found): 7

| ID | Layer | Test | Data sent | Expected | Actual | Result |
|---|---|---|---|---|---|---|
| API-01 | API | POST /auth with valid credentials | admin / password123 | 200 + non-empty token | 200 {"token":"da2fdad946738bc"} | ✅ PASS |
| API-02 | API | POST /auth with wrong password (negative) | admin / wrong-pass | 401 (or 400/403) and NO token | 200 {"reason":"Bad credentials"} | ❌ FAIL (bug) |
| API-03 | API | POST /auth with empty JSON body (negative) | {} | 400/401 and NO token | 200 {"reason":"Bad credentials"} | ❌ FAIL (bug) |
| BE-01 | Backend | Saved booking equals what was sent (all fields) | Ravi Tester, 480, deposit true, 2026-12-10..15, Breakfast | every saved field identical to input | 200 {"firstname":"Ravi","lastname":"Tester","totalprice":480,"depositpaid":true,"bookingdates":{"checkin":"2026-12-10","checkout":"2026-12-15"},"additionalneeds":"B... | ✅ PASS |
| BE-02 | Backend | Price -100 must be rejected | totalprice = -100 | rejected with 400 (server must refuse invalid data, never 500, never saved) | create -> 200 {"bookingid":4374,"booking":{"firstname":"Neg","lastname":"Tester","totalprice":-100,"depositpaid":true,"bookingdates":{"checkin":"2026-12-10","checkout":"2026-... // SAVED as id 4374: price=-100 checkin=2026-12-10 checkout=2026-12-15 | ❌ FAIL (bug) |
| BE-03 | Backend | Checkout before check-in must be rejected | checkin 2026-12-20, checkout 2026-12-10 | rejected with 400 (server must refuse invalid data, never 500, never saved) | create -> 200 {"bookingid":4384,"booking":{"firstname":"Dates","lastname":"Tester","totalprice":200,"depositpaid":true,"bookingdates":{"checkin":"2026-12-20","checkout":"2026... // SAVED as id 4384: price=200 checkin=2026-12-20 checkout=2026-12-10 | ❌ FAIL (bug) |
| BE-04 | Backend | Price "abc" (text) must be rejected | totalprice = "abc" | rejected with 400 (server must refuse invalid data, never 500, never saved) | create -> 200 {"bookingid":4390,"booking":{"firstname":"Text","lastname":"Tester","totalprice":null,"depositpaid":true,"bookingdates":{"checkin":"2026-12-10","checkout":"2026... // SAVED as id 4390: price=<nil> checkin=2026-12-10 checkout=2026-12-15 | ❌ FAIL (bug) |
| API-04 | API | POST /booking creates a booking | Asha Tester, price 250, 2026-12-20..25 | 200 + bookingid | 200 {"bookingid":4399,"booking":{"firstname":"Asha","lastname":"Tester","totalprice":250,"depositpaid":true,"bookingdates":{"checkin":"2026-12-20","checkout":"2026-... | ✅ PASS |
| API-05 | API | GET /booking/{id} returns the data that was sent | /booking/4399 | 200 + same firstname, lastname, price | 200 {"firstname":"Asha","lastname":"Tester","totalprice":250,"depositpaid":true,"bookingdates":{"checkin":"2026-12-20","checkout":"2026-12-25"},"additionalneeds":"B... | ✅ PASS |
| API-06 | API | PUT /booking/{id} with token updates the name | firstname=Meera, price=300 + Cookie: token | 200 + firstname Meera | 200 {"firstname":"Meera","lastname":"Tester","totalprice":300,"depositpaid":true,"bookingdates":{"checkin":"2026-12-21","checkout":"2026-12-26"},"additionalneeds":"... | ✅ PASS |
| API-07 | API | PUT /booking/{id} WITHOUT token (negative) | no Cookie header | 401 or 403 | 403 Forbidden | ✅ PASS |
| API-08 | API | DELETE /booking/{id} WITHOUT token (negative) | no Cookie header | 401 or 403 | 403 Forbidden | ✅ PASS |
| API-09 | API | DELETE /booking/{id} with token | Cookie: token | 200 or 204 (201 means 'Created' = wrong) | 201 Created | ❌ FAIL (bug) |
| API-10 | API | GET deleted booking is gone | /booking/4399 | 404 | 404 Not Found | ✅ PASS |
| API-11 | API | POST /booking without firstname (negative) | body has no firstname | 400 (client error), never 500 | 500 Internal Server Error | ❌ FAIL (bug) |
| API-12 | API | GET /booking/99999999 unknown id (negative) | id 99999999 | 404 | 404 Not Found | ✅ PASS |
| API-13 | API | POST /booking with broken JSON (negative) | {"firstname": "Asha",  | 400, never 500 | 400 Bad Request | ✅ PASS |
| API-14 | API | GET /booking answers in a reasonable time | list all bookings | 200 in under 3000 ms | 200 in 998 ms | ✅ PASS |
| API-15 | API | Create response has no secret fields | create booking | no password/token field in body | 200 {"bookingid":4433,"booking":{"firstname":"Leak","lastname":"Tester","totalprice":50,"depositpaid":true,"bookingdates":{"checkin":"2026-12-20","checkout":"2026-1... | ✅ PASS |
