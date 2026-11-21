package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestServer(t *testing.T, limit int) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(statsHandler{maxItems: limit})
	t.Cleanup(srv.Close)
	return srv
}

func post(t *testing.T, url, body string) (*http.Response, string) {
	t.Helper()
	resp, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

func TestStatsOK(t *testing.T) {
	srv := newTestServer(t, 10)
	resp, body := post(t, srv.URL, `{"numbers":[2,4,4,4,5,5,7,9]}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%d %s", resp.StatusCode, body)
	}
	var got summary
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	if got != (summary{Count: 8, Mean: 5, Variance: 4}) {
		t.Fatalf("%+v", got)
	}
}

func TestStatsRejects(t *testing.T) {
	srv := newTestServer(t, 3)
	for body, code := range map[string]int{
		"{oops":                 http.StatusBadRequest,
		`{"nums":[1]}`:          http.StatusBadRequest,
		`{"numbers":[1,2,3,4]}`: http.StatusRequestEntityTooLarge,
	} {
		if resp, _ := post(t, srv.URL, body); resp.StatusCode != code {
			t.Errorf("%s: %d, want %d", body, resp.StatusCode, code)
		}
	}
	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed || resp.Header.Get("Allow") != "POST" {
		t.Fatalf("GET: %d", resp.StatusCode)
	}
}
