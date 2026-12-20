package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

func TestForward(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		w.WriteHeader(201)
		fmt.Fprint(w, r.Method, " ", r.URL.RequestURI(), " ", string(b), " ", r.Header.Get("X-KuGate"))
	}))
	defer upstream.Close()
	target, _ := url.Parse(upstream.URL)
	h := gateway(target)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/jobs?id=7", strings.NewReader("demo")))
	if w.Code != 201 || w.Body.String() != "POST /jobs?id=7 demo local" {
		t.Fatal(w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/healthz", nil))
	if w.Code != 200 || w.Body.String() != "ok\n" {
		t.Fatal(w.Code, w.Body.String())
	}
}

func TestBurst(t *testing.T) {
	const n = 10
	arrivals := make(chan time.Time, n)
	h := pace(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { arrivals <- time.Now() }))
	start := time.Now()
	for i := 0; i < n; i++ {
		go h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/jobs", nil))
	}
	for i := 0; i < n; i++ {
		at := <-arrivals
		if os.Getenv("CHECK_PACE") == "1" && at.Sub(start) < time.Duration(i)*200*time.Millisecond-40*time.Millisecond {
			t.Fatalf("request %d arrived too early at %v", i+1, at.Sub(start))
		}
		t.Logf("request %02d  +%v", i+1, at.Sub(start).Round(time.Microsecond))
	}
}
