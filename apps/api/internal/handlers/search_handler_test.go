package handlers

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ffarham/personal-website/internal/llm"
)

type sseEvent struct {
	event string
	data  string
}

// parseSSE parses a stream the same way a browser EventSource does: data lines
// within one event are joined with newlines.
func parseSSE(t *testing.T, body string) []sseEvent {
	t.Helper()

	var events []sseEvent
	var current sseEvent
	var dataLines []string
	scanner := bufio.NewScanner(strings.NewReader(body))
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case line == "":
			if current.event != "" {
				current.data = strings.Join(dataLines, "\n")
				events = append(events, current)
			}
			current, dataLines = sseEvent{}, nil
		case strings.HasPrefix(line, "event: "):
			current.event = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			dataLines = append(dataLines, strings.TrimPrefix(line, "data: "))
		default:
			t.Fatalf("unexpected SSE line %q", line)
		}
	}
	return events
}

func TestSSEWriterMultiLineData(t *testing.T) {
	rec := httptest.NewRecorder()
	sse := &sseWriter{w: rec, flusher: rec}

	sse.send("summary", "line one\nline two")

	events := parseSSE(t, rec.Body.String())
	if len(events) != 1 || events[0].data != "line one\nline two" {
		t.Fatalf("expected one event preserving newlines, got %+v", events)
	}
}

func TestSearchHandlerStreamsDocumentsSummaryAndComplete(t *testing.T) {
	t.Cleanup(llm.SetProvider(&llm.Fake{}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/search?query=python", nil)
	rec := httptest.NewRecorder()

	SearchHandler(rec, req)

	if ct := rec.Header().Get("Content-Type"); ct != "text/event-stream" {
		t.Errorf("expected text/event-stream, got %q", ct)
	}

	events := parseSSE(t, rec.Body.String())
	if len(events) == 0 || events[len(events)-1].event != "complete" {
		t.Fatalf("expected stream to end with a complete event, got %+v", events)
	}

	var documents int
	var summary strings.Builder
	for _, e := range events {
		switch e.event {
		case "documents":
			documents++
		case "summary":
			summary.WriteString(e.data)
		case "error":
			t.Errorf("unexpected error event: %s", e.data)
		}
	}
	if documents != 1 {
		t.Errorf("expected exactly one documents event, got %d", documents)
	}
	if summary.Len() == 0 {
		t.Errorf("expected a streamed summary")
	}
}

func TestSearchHandlerRejectsMissingQuery(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/search", nil)
	rec := httptest.NewRecorder()

	SearchHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}
