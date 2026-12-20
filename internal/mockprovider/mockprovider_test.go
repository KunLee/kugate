package mockprovider_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/KunLee/kugate/internal/mockprovider"
)

// order is the JSON contract the mock provider must honour.
// The test keeps its own copy on purpose: if the implementation renames a
// field, these tests fail instead of silently following the change.
type order struct {
	ID       int     `json:"id"`
	Customer string  `json:"customer"`
	Status   string  `json:"status"`
	Total    float64 `json:"total"`
}

// newHandler builds the provider with logs discarded so test output stays readable.
func newHandler() http.Handler {
	return mockprovider.New(log.New(io.Discard, "", 0))
}

// serve sends one request through the handler without opening a network port.
func serve(h http.Handler, method, target string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, target, nil))
	return w
}

func TestRoutes(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		target     string
		wantStatus int
		wantJSON   bool
	}{
		{"health", "GET", "/health", http.StatusOK, false},
		{"list orders", "GET", "/api/orders", http.StatusOK, true},
		{"found order", "GET", "/api/orders/1", http.StatusOK, true},
		{"missing order", "GET", "/api/orders/999", http.StatusNotFound, false},
		{"non-numeric id", "GET", "/api/orders/abc", http.StatusNotFound, false},
		{"wrong method", "DELETE", "/api/orders", http.StatusMethodNotAllowed, false},
		{"unknown path", "GET", "/api/customers", http.StatusNotFound, false},
	}

	h := newHandler()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := serve(h, tc.method, tc.target)

			if w.Code != tc.wantStatus {
				t.Fatalf("%s %s: status = %d, want %d (body %q)",
					tc.method, tc.target, w.Code, tc.wantStatus, w.Body.String())
			}
			if tc.wantJSON {
				if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
					t.Errorf("Content-Type = %q, want application/json", ct)
				}
			}
		})
	}
}

func TestHealthBody(t *testing.T) {
	w := serve(newHandler(), "GET", "/health")

	if got := strings.TrimSpace(w.Body.String()); got != "ok" {
		t.Fatalf("body = %q, want %q", got, "ok")
	}
}

func TestListOrders(t *testing.T) {
	w := serve(newHandler(), "GET", "/api/orders")

	var orders []order
	if err := json.NewDecoder(w.Body).Decode(&orders); err != nil {
		t.Fatalf("decode list: %v (status %d)", err, w.Code)
	}
	if len(orders) < 2 {
		t.Fatalf("got %d orders, want at least 2", len(orders))
	}

	seen := map[int]bool{}
	for _, o := range orders {
		if o.ID <= 0 || o.Customer == "" || o.Status == "" || o.Total <= 0 {
			t.Errorf("incomplete order: %+v", o)
		}
		if seen[o.ID] {
			t.Errorf("duplicate order id %d", o.ID)
		}
		seen[o.ID] = true
	}
	if !seen[1] {
		t.Error("list must contain order 1")
	}
}

func TestGetOrder(t *testing.T) {
	h := newHandler()

	var listed []order
	if err := json.NewDecoder(serve(h, "GET", "/api/orders").Body).Decode(&listed); err != nil {
		t.Fatalf("decode list: %v", err)
	}

	// Every listed order must be retrievable by id, with identical content.
	for _, want := range listed {
		w := serve(h, "GET", "/api/orders/"+strconv.Itoa(want.ID))
		if w.Code != http.StatusOK {
			t.Fatalf("order %d: status = %d", want.ID, w.Code)
		}
		var got order
		if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
			t.Fatalf("order %d: decode: %v", want.ID, err)
		}
		if got != want {
			t.Errorf("order %d = %+v, want %+v", want.ID, got, want)
		}
	}
}

func TestRequestLogging(t *testing.T) {
	var buf bytes.Buffer
	h := mockprovider.New(log.New(&buf, "", 0))

	serve(h, "GET", "/api/orders/1")

	if line := buf.String(); !strings.Contains(line, "GET") || !strings.Contains(line, "/api/orders/1") {
		t.Fatalf("log = %q, want method and path", line)
	}
}
