package apitests

import (
	"fmt"
	"testing"
)

// BE-01  Saved data must equal what was sent (every field).
func TestBE01_SavedDataMatchesSent(t *testing.T) {
	token := getToken(t)
	p := samplePayload("Ravi", 480, "2026-12-10", "2026-12-15")
	r := call(t, "POST", "/booking", p, nil)
	id := bookingID(r)
	if id == 0 {
		t.Fatalf("create failed: %s", r)
	}
	defer cleanup(t, id, token)
	g := call(t, "GET", fmt.Sprintf("/booking/%d", id), nil, nil)
	m := g.JSON()
	d, _ := m["bookingdates"].(map[string]interface{})
	ok := m["firstname"] == "Ravi" && m["lastname"] == "Tester" && m["totalprice"] == float64(480) &&
		m["depositpaid"] == true && m["additionalneeds"] == "Breakfast" &&
		d != nil && d["checkin"] == "2026-12-10" && d["checkout"] == "2026-12-15"
	record(t, "BE-01", "Backend", "Saved booking equals what was sent (all fields)",
		"Ravi Tester, 480, deposit true, 2026-12-10..15, Breakfast",
		"every saved field identical to input", g.String(), ok)
}

// ruleTest sends a booking that breaks a business rule, then reads back what was stored.
func ruleTest(t *testing.T, id, name, sent string, payload map[string]interface{}) {
	token := getToken(t)
	r := call(t, "POST", "/booking", payload, nil)
	bid := bookingID(r)
	defer cleanup(t, bid, token)

	actual := "create -> " + r.String()
	if bid != 0 {
		g := call(t, "GET", fmt.Sprintf("/booking/%d", bid), nil, nil)
		m := g.JSON()
		d, _ := m["bookingdates"].(map[string]interface{})
		actual += fmt.Sprintf(" || SAVED as id %d: price=%v checkin=%v checkout=%v", bid, m["totalprice"], d["checkin"], d["checkout"])
	}
	record(t, id, "Backend", name, sent,
		"rejected with 400 (server must refuse invalid data, never 500, never saved)", actual,
		inList(r.Status, 400, 422) && bid == 0)
}

// BE-02 Negative price
func TestBE02_NegativePrice(t *testing.T) {
	ruleTest(t, "BE-02", "Price -100 must be rejected", "totalprice = -100",
		samplePayload("Neg", -100, "2026-12-10", "2026-12-15"))
}

// BE-03 Checkout before check-in
func TestBE03_CheckoutBeforeCheckin(t *testing.T) {
	ruleTest(t, "BE-03", "Checkout before check-in must be rejected",
		"checkin 2026-12-20, checkout 2026-12-10",
		samplePayload("Dates", 200, "2026-12-20", "2026-12-10"))
}

// BE-04 Price is text
func TestBE04_PriceIsText(t *testing.T) {
	ruleTest(t, "BE-04", `Price "abc" (text) must be rejected`, `totalprice = "abc"`,
		samplePayload("Text", "abc", "2026-12-10", "2026-12-15"))
}
