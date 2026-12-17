package v24

import (
	"context"
	"errors"
	"fmt"

	"github.com/justwatch/facebook-marketing-api-golang-sdk/fb"
)

// UpcomingEventService works on Instagram upcoming events, the events reminder ads point to.
// It needs the instagram_manage_upcoming_events permission.
// See https://developers.facebook.com/docs/instagram-platform/instagram-api-with-facebook-login/upcoming-events
type UpcomingEventService struct {
	c *fb.Client
}

// UpcomingEvent is an event on an Instagram professional account.
type UpcomingEvent struct {
	ID        string  `json:"id,omitempty"`
	Title     string  `json:"title,omitempty"`
	StartTime fb.Time `json:"start_time"`
}

// List returns the upcoming events of an Instagram account.
func (s *UpcomingEventService) List(ctx context.Context, igUserID string) ([]UpcomingEvent, error) {
	res := []UpcomingEvent{}
	err := s.c.GetList(ctx, fb.NewRoute(Version, "/%s/upcoming_events", igUserID).Fields("id", "title", "start_time").String(), &res)
	if err != nil {
		return nil, err
	}

	return res, nil
}

// Create creates an upcoming event on an Instagram account and returns its ID.
func (s *UpcomingEventService) Create(ctx context.Context, igUserID string, e UpcomingEvent) (string, error) {
	if e.ID != "" {
		return "", fmt.Errorf("cannot create upcoming event that already exists: %s", e.ID)
	} else if igUserID == "" {
		return "", errors.New("cannot create upcoming event without instagram user id")
	}

	res := &fb.MinimalResponse{}
	url := fb.NewRoute(Version, "/%s/upcoming_events", igUserID).String()
	err := s.c.PostJSON(ctx, url, e, res)
	if err != nil {
		return "", fmt.Errorf("could not POST to %q: %w", url, err)
	} else if err = res.GetError(); err != nil {
		return "", fmt.Errorf("got error response from POST to %q: %w", url, err)
	} else if res.ID == "" {
		return "", errors.New("creating upcoming event failed")
	}

	return res.ID, nil
}
