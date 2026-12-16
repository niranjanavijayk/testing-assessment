package apitests

import "testing"

// API-01  Valid login returns 200 and a token
func TestAPI01_Auth_Valid(t *testing.T) {
	r := call(t, "POST", "/auth", map[string]string{"username": "admin", "password": "password123"}, nil)
	tok, _ := r.JSON()["token"].(string)
	record(t, "API-01", "API", "POST /auth with valid credentials",
		"admin / password123", "200 + non-empty token", r.String(), r.Status == 200 && tok != "")
}

// API-02  Wrong password must be rejected (negative)
func TestAPI02_Auth_WrongPassword(t *testing.T) {
	r := call(t, "POST", "/auth", map[string]string{"username": "admin", "password": "wrong-pass"}, nil)
	tok, _ := r.JSON()["token"].(string)
	record(t, "API-02", "API", "POST /auth with wrong password (negative)",
		"admin / wrong-pass", "401 (or 400/403) and NO token", r.String(),
		inList(r.Status, 400, 401, 403) && tok == "")
}

// API-03  Empty body to /auth (negative)
func TestAPI03_Auth_EmptyBody(t *testing.T) {
	r := call(t, "POST", "/auth", "{}", nil)
	tok, _ := r.JSON()["token"].(string)
	record(t, "API-03", "API", "POST /auth with empty JSON body (negative)",
		"{}", "400/401 and NO token", r.String(), inList(r.Status, 400, 401, 403) && tok == "")
}
