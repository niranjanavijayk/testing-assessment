package apitests

import (
	"fmt"
	"testing"
)

// Full lifecycle: create -> read -> update -> (no-token checks) -> delete -> read again
func TestAPI_BookingLifecycle(t *testing.T) {
	token := getToken(t)
	auth := map[string]string{"Cookie": "token=" + token}
	payload := samplePayload("Asha", 250, "2026-12-20", "2026-12-25")

	// API-04 Create
	r := call(t, "POST", "/booking", payload, nil)
	id := bookingID(r)
	record(t, "API-04", "API", "POST /booking creates a booking",
		"Asha Tester, price 250, 2026-12-20..25", "200 + bookingid", r.String(), r.Status == 200 && id != 0)
	if id == 0 {
		t.Fatal("booking not created; stopping lifecycle")
	}
	defer cleanup(t, id, token)
	path := fmt.Sprintf("/booking/%d", id)

	// API-05 Read
	r = call(t, "GET", path, nil, nil)
	m := r.JSON()
	same := m["firstname"] == "Asha" && m["lastname"] == "Tester" && m["totalprice"] == float64(250)
	record(t, "API-05", "API", "GET /booking/{id} returns the data that was sent",
		path, "200 + same firstname, lastname, price", r.String(), r.Status == 200 && same)

	// API-06 Update with token
	upd := samplePayload("Meera", 300, "2026-12-21", "2026-12-26")
	r = call(t, "PUT", path, upd, auth)
	record(t, "API-06", "API", "PUT /booking/{id} with token updates the name",
		"firstname=Meera, price=300 + Cookie: token", "200 + firstname Meera", r.String(),
		r.Status == 200 && r.JSON()["firstname"] == "Meera")

	// API-07 Update without token (negative)
	r = call(t, "PUT", path, upd, nil)
	record(t, "API-07", "API", "PUT /booking/{id} WITHOUT token (negative)",
		"no Cookie header", "401 or 403", r.String(), inList(r.Status, 401, 403))

	// API-08 Delete without token (negative)
	r = call(t, "DELETE", path, nil, nil)
	record(t, "API-08", "API", "DELETE /booking/{id} WITHOUT token (negative)",
		"no Cookie header", "401 or 403", r.String(), inList(r.Status, 401, 403))

	// API-09 Delete with token
	r = call(t, "DELETE", path, nil, auth)
	record(t, "API-09", "API", "DELETE /booking/{id} with token",
		"Cookie: token", "200 or 204 (201 means 'Created' = wrong)", r.String(), inList(r.Status, 200, 204))

	// API-10 Read deleted booking
	r = call(t, "GET", path, nil, nil)
	record(t, "API-10", "API", "GET deleted booking is gone",
		path, "404", r.String(), r.Status == 404)
}

// API-11 Create without firstname (negative)
func TestAPI11_Create_MissingFirstname(t *testing.T) {
	token := getToken(t)
	p := samplePayload("", 100, "2026-12-20", "2026-12-25")
	delete(p, "firstname")
	r := call(t, "POST", "/booking", p, nil)
	defer cleanup(t, bookingID(r), token)
	record(t, "API-11", "API", "POST /booking without firstname (negative)",
		"body has no firstname", "400 (client error), never 500", r.String(), inList(r.Status, 400, 422))
}

// API-12 Get a booking that does not exist (negative)
func TestAPI12_Get_UnknownID(t *testing.T) {
	r := call(t, "GET", "/booking/99999999", nil, nil)
	record(t, "API-12", "API", "GET /booking/99999999 unknown id (negative)",
		"id 99999999", "404", r.String(), r.Status == 404)
}

// API-13 Malformed JSON (negative)
func TestAPI13_Create_MalformedJSON(t *testing.T) {
	token := getToken(t)
	r := call(t, "POST", "/booking", `{"firstname": "Asha", `, nil)
	defer cleanup(t, bookingID(r), token)
	record(t, "API-13", "API", "POST /booking with broken JSON (negative)",
		`{"firstname": "Asha", `, "400, never 500", r.String(), inList(r.Status, 400, 422))
}

// API-14 Speed
func TestAPI14_ResponseTime(t *testing.T) {
	r := call(t, "GET", "/booking", nil, nil)
	record(t, "API-14", "API", "GET /booking answers in a reasonable time",
		"list all bookings", "200 in under 3000 ms", fmt.Sprintf("%d in %d ms", r.Status, r.Elapsed.Milliseconds()),
		r.Status == 200 && r.Elapsed.Milliseconds() < 3000)
}

// API-15 Response must not leak extra/secret fields
func TestAPI15_NoSecretFields(t *testing.T) {
	token := getToken(t)
	r := call(t, "POST", "/booking", samplePayload("Leak", 50, "2026-12-20", "2026-12-22"), nil)
	id := bookingID(r)
	defer cleanup(t, id, token)
	b, _ := r.JSON()["booking"].(map[string]interface{})
	_, hasPwd := b["password"]
	_, hasTok := b["token"]
	record(t, "API-15", "API", "Create response has no secret fields",
		"create booking", "no password/token field in body", r.String(), r.Status == 200 && !hasPwd && !hasTok)
}
