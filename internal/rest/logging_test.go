package rest

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zeithrold/magnifier/internal/indices"
)

func TestModuleLogging(t *testing.T) {
	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	server := NewServer(indices.New())
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{"PUT", "/articles/_doc/private-id?key=private-query", 201},
		{"PUT", "/articles", 400},
		{"DELETE", "/articles", 200},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		if tc.status == 201 {
			req = httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{"value":"private-body"}`))
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		if rec.Code != tc.status || !json.Valid(rec.Body.Bytes()) {
			t.Fatalf("unexpected response: %d %s", rec.Code, rec.Body)
		}
	}
	if strings.Contains(buf.String(), "private-") {
		t.Fatalf("request data leaked: %s", buf.String())
	}
	type logEvent struct {
		Module, Level, Msg string
		Index              struct{ Name, UUID string }
		HTTP               struct {
			Method, Route string
			Status        int
		}
	}
	var events []logEvent
	for _, line := range bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n")) {
		var event logEvent
		if err := json.Unmarshal(line, &event); err != nil {
			t.Fatal(err)
		}
		events = append(events, event)
	}
	if len(events) != 5 {
		t.Fatalf("unexpected logs: %s", buf.String())
	}
	if events[0].Module != "indices" || events[0].Msg != "index created" || events[0].Index.Name != "articles" || events[0].Index.UUID == "" || events[3].Msg != "index deleted" || events[3].Index != events[0].Index {
		t.Fatalf("unexpected index events: %s", buf.String())
	}
	if events[1].Module != "rest" || events[1].HTTP.Route != "/:index/_doc/:id" || events[1].HTTP.Status != 201 || events[2].HTTP.Status != 400 || events[2].Level != "WARN" || events[4].HTTP.Status != 200 {
		t.Fatalf("unexpected request events: %s", buf.String())
	}
}
