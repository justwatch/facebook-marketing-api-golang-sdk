package v24

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/go-kit/log"
	"github.com/justwatch/facebook-marketing-api-golang-sdk/fb"
)

func TestUpcomingEventCreate(t *testing.T) {
	client := fb.NewClient(log.NewNopLogger(), "token", "")
	client.Client = &http.Client{Transport: instagramCommentsRoundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodPost || request.URL.Path != "/v24.0/17841400000000000/upcoming_events" {
			t.Fatalf("request = %s %s", request.Method, request.URL.Path)
		}
		body, err := io.ReadAll(request.Body)
		if err != nil {
			t.Fatalf("read request: %v", err)
		}
		if got, want := strings.TrimSpace(string(body)), `{"title":"Dune premiere","start_time":"2026-12-17T19:00:00+0000"}`; got != want {
			t.Fatalf("body = %s, want %s", got, want)
		}

		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Body:       io.NopCloser(strings.NewReader(`{"id":"18084386264734800"}`)),
			Request:    request,
		}, nil
	})}
	service := &UpcomingEventService{c: client}

	id, err := service.Create(context.Background(), "17841400000000000", UpcomingEvent{
		Title:     "Dune premiere",
		StartTime: fb.Time(time.Date(2026, 12, 17, 19, 0, 0, 0, time.UTC)),
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if id != "18084386264734800" {
		t.Fatalf("id = %q", id)
	}
}

func TestUpcomingEventList(t *testing.T) {
	client := fb.NewClient(log.NewNopLogger(), "token", "")
	client.Client = &http.Client{Transport: instagramCommentsRoundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodGet || request.URL.Path != "/v24.0/17841400000000000/upcoming_events" {
			t.Fatalf("request = %s %s", request.Method, request.URL.Path)
		}

		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Body:       io.NopCloser(strings.NewReader(`{"data":[{"id":"18084386264734800","title":"Dune premiere","start_time":"2026-12-17T19:00:00+0000"}]}`)),
			Request:    request,
		}, nil
	})}
	service := &UpcomingEventService{c: client}

	events, err := service.List(context.Background(), "17841400000000000")
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(events) != 1 || events[0].ID != "18084386264734800" || events[0].Title != "Dune premiere" {
		t.Fatalf("events = %+v", events)
	}
	if got := time.Time(events[0].StartTime); !got.Equal(time.Date(2026, 12, 17, 19, 0, 0, 0, time.UTC)) {
		t.Fatalf("start time = %s", got)
	}
}

// Meta returns only the event ID on read; sending the creative back must not invent a start time.
func TestAssetFeedSpecUpcomingEventsRoundTrip(t *testing.T) {
	spec := AssetFeedSpec{}
	if err := json.Unmarshal([]byte(`{"upcoming_events":[{"event_id":"18084386264734800","updated_time":"1795069951"}]}`), &spec); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	out, err := json.Marshal(spec)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if got, want := string(out), `{"upcoming_events":[{"event_id":"18084386264734800"}]}`; got != want {
		t.Fatalf("spec = %s, want %s", got, want)
	}
}
