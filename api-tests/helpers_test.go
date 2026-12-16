package apitests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// baseURL can be overridden:  BASE_URL=https://other-host go test ./...
var baseURL = getenv("BASE_URL", "https://restful-booker.herokuapp.com")

func getenv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

var client = &http.Client{Timeout: 30 * time.Second}

// Result is one row of the evidence report written after the run.
type Result struct {
	ID, Layer, Name, Sent, Expected, Actual, Status string
}

var (
	mu      sync.Mutex
	results []Result
)

// Resp wraps an HTTP response.
type Resp struct {
	Status  int
	Body    []byte
	Elapsed time.Duration
}

func (r Resp) JSON() map[string]interface{} {
	var m map[string]interface{}
	_ = json.Unmarshal(r.Body, &m)
	return m
}

func (r Resp) String() string {
	s := strings.TrimSpace(string(r.Body))
	if len(s) > 160 {
		s = s[:160] + "..."
	}
	return fmt.Sprintf("%d %s", r.Status, s)
}

// call sends one HTTP request. body may be nil, a raw string, or any JSON-able value.
func call(t *testing.T, method, path string, body interface{}, headers map[string]string) Resp {
	t.Helper()
	var rdr io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		rdr = strings.NewReader(b)
	default:
		j, err := json.Marshal(b)
		if err != nil {
			t.Fatal(err)
		}
		rdr = bytes.NewReader(j)
	}
	req, err := http.NewRequest(method, baseURL+path, rdr)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	start := time.Now()
	res, err := client.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	return Resp{Status: res.StatusCode, Body: data, Elapsed: time.Since(start)}
}

// record stores a result row and fails the test if the check did not pass.
// A FAIL means: the server behaved differently from what is expected = a BUG FOUND.
func record(t *testing.T, id, layer, name, sent, expected, actual string, pass bool) {
	t.Helper()
	st := "PASS"
	if !pass {
		st = "FAIL"
	}
	mu.Lock()
	results = append(results, Result{id, layer, name, sent, expected, actual, st})
	mu.Unlock()
	t.Logf("[%s][%s] %s | sent: %s | expected: %s | actual: %s | %s", id, layer, name, sent, expected, actual, st)
	if !pass {
		t.Errorf("%s %s -> expected %s, actual %s", id, name, expected, actual)
	}
}

func inList(code int, allowed ...int) bool {
	for _, a := range allowed {
		if code == a {
			return true
		}
	}
	return false
}

func getToken(t *testing.T) string {
	t.Helper()
	r := call(t, "POST", "/auth", map[string]string{"username": "admin", "password": "password123"}, nil)
	tok, _ := r.JSON()["token"].(string)
	if tok == "" {
		t.Fatalf("could not obtain token: %s", r)
	}
	return tok
}

func samplePayload(first string, price interface{}, checkin, checkout string) map[string]interface{} {
	return map[string]interface{}{
		"firstname":       first,
		"lastname":        "Tester",
		"totalprice":      price,
		"depositpaid":     true,
		"bookingdates":    map[string]string{"checkin": checkin, "checkout": checkout},
		"additionalneeds": "Breakfast",
	}
}

func bookingID(r Resp) int {
	if f, ok := r.JSON()["bookingid"].(float64); ok {
		return int(f)
	}
	return 0
}

func cleanup(t *testing.T, id int, token string) {
	if id == 0 {
		return
	}
	call(t, "DELETE", fmt.Sprintf("/booking/%d", id), nil, map[string]string{"Cookie": "token=" + token})
}

// ---- report writing -------------------------------------------------------

func TestMain(m *testing.M) {
	code := m.Run()
	writeReports()
	os.Exit(code)
}

func writeReports() {
	_ = os.MkdirAll("results", 0o755)
	var sb strings.Builder
	pass, fail := 0, 0
	for _, r := range results {
		if r.Status == "PASS" {
			pass++
		} else {
			fail++
		}
	}
	sb.WriteString("# API & Backend Test Results\n\n")
	sb.WriteString(fmt.Sprintf("Run at: %s  \nTarget: %s  \nTotal: %d | Passed: %d | Failed (bugs found): %d\n\n",
		time.Now().Format("2006-01-02 15:04:05"), baseURL, len(results), pass, fail))
	sb.WriteString("| ID | Layer | Test | Data sent | Expected | Actual | Result |\n|---|---|---|---|---|---|---|\n")
	esc := func(s string) string {
		s = strings.ReplaceAll(s, "|", "/")
		s = strings.ReplaceAll(s, "\n", " ")
		return s
	}
	for _, r := range results {
		icon := "✅ PASS"
		if r.Status == "FAIL" {
			icon = "❌ FAIL (bug)"
		}
		sb.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s | %s | %s |\n",
			r.ID, r.Layer, esc(r.Name), esc(r.Sent), esc(r.Expected), esc(r.Actual), icon))
	}
	_ = os.WriteFile("results/api-test-results.md", []byte(sb.String()), 0o644)
	j, _ := json.MarshalIndent(results, "", "  ")
	_ = os.WriteFile("results/api-test-results.json", j, 0o644)
}
