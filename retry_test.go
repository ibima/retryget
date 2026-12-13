package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func noSleep(time.Duration) {}

func TestBackoffCap(t *testing.T) {
	base := 100 * time.Millisecond
	max := 250 * time.Millisecond
	if got := Backoff(base, max, 1); got != base {
		t.Fatalf("first retry = %v, want %v", got, base)
	}
	if got := Backoff(base, max, 2); got != 200*time.Millisecond {
		t.Fatalf("second retry = %v, want 200ms", got)
	}
	if got := Backoff(base, max, 6); got != max {
		t.Fatalf("capped retry = %v, want %v", got, max)
	}
}

func TestFetchRetriesThenSucceeds(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls < 3 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.Write([]byte("ok"))
	}))
	defer server.Close()

	out := Fetch(context.Background(), server.URL, Config{Attempts: 4, Sleep: noSleep})
	if !out.OK() {
		t.Fatalf("expected success, got %+v", out)
	}
	if out.Attempts != 3 || calls != 3 {
		t.Fatalf("attempts = %d, calls = %d, want 3", out.Attempts, calls)
	}
	if out.BodyBytes != 2 {
		t.Fatalf("body bytes = %d, want 2", out.BodyBytes)
	}
}

func TestFetchGivesUp(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	out := Fetch(context.Background(), server.URL, Config{Attempts: 3, Sleep: noSleep})
	if out.OK() {
		t.Fatalf("expected failure, got %+v", out)
	}
	if out.Attempts != 3 {
		t.Fatalf("attempts = %d, want 3", out.Attempts)
	}
	if out.Status != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", out.Status)
	}
}

func TestFetchSkipsClientErrors(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	out := Fetch(context.Background(), server.URL, Config{Attempts: 4, Sleep: noSleep})
	if out.Attempts != 1 || calls != 1 {
		t.Fatalf("attempts = %d, calls = %d, want 1", out.Attempts, calls)
	}
	if out.Status != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", out.Status)
	}
}

func TestWriteSummary(t *testing.T) {
	outcomes := []Outcome{
		{URL: "https://a.test", Status: 200, Attempts: 1, DurationMS: 12, BodyBytes: 3},
		{URL: "https://b.test", Err: "dial failed"},
	}
	var buf bytes.Buffer
	stamp := time.Date(2024, time.January, 2, 3, 4, 5, 0, time.UTC)
	if err := WriteSummary(&buf, NewSummary(outcomes, stamp)); err != nil {
		t.Fatalf("write summary: %v", err)
	}
	var decoded Summary
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("decode summary: %v", err)
	}
	if decoded.Total != 2 || decoded.Succeeded != 1 || decoded.Failed != 1 {
		t.Fatalf("counts = %+v", decoded)
	}
	if decoded.GeneratedAt != "2024-01-02T03:04:05Z" {
		t.Fatalf("generated_at = %q", decoded.GeneratedAt)
	}
	if !strings.Contains(buf.String(), "\"ok\": false") {
		t.Fatalf("missing ok field: %s", buf.String())
	}
}

func TestReadURLs(t *testing.T) {
	input := "# dns endpoints\n\n  https://a.test  \nhttps://b.test\n"
	urls, err := readURLs(strings.NewReader(input))
	if err != nil {
		t.Fatalf("read urls: %v", err)
	}
	if len(urls) != 2 {
		t.Fatalf("got %d urls, want 2", len(urls))
	}
	if urls[0] != "https://a.test" || urls[1] != "https://b.test" {
		t.Fatalf("unexpected urls: %v", urls)
	}
}
