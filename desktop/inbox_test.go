package main

import (
	"testing"

	"github.com/Salim8519/Peregrine/engine"
	"github.com/Salim8519/Peregrine/internal/api"
)

func capt(u string) *api.Capture { return &api.Capture{Request: engine.Request{URL: u}} }

// Bug: the browser starts the app for a link and the link arrives before the UI has
// loaded. The capture event went to nobody, so the window opened with no add dialog and
// the user had to click the link again. The inbox keeps it until the UI asks.
func TestInboxKeepsLinkUntilUIReady(t *testing.T) {
	var in captureInbox
	in.captured(capt("https://example.com/a.zip"))
	got := in.take()
	if got == nil || got.URL != "https://example.com/a.zip" {
		t.Fatalf("take() = %+v, want the early link", got)
	}
	if again := in.take(); again != nil {
		t.Fatalf("second take() = %+v, want nil (handed over once)", again)
	}
}

func TestInboxNewestLinkWins(t *testing.T) {
	var in captureInbox
	in.captured(capt("https://example.com/old.zip"))
	in.captured(capt("https://example.com/new.zip"))
	if got := in.take(); got == nil || got.URL != "https://example.com/new.zip" {
		t.Fatalf("take() = %+v, want the newest link", got)
	}
}

// Once the UI is listening, links reach it as events; the inbox must not keep them, or a
// later reload would show an old link again.
func TestInboxIgnoresLinksAfterUIReady(t *testing.T) {
	var in captureInbox
	if got := in.take(); got != nil {
		t.Fatalf("take() on empty inbox = %+v", got)
	}
	in.captured(capt("https://example.com/live.zip"))
	if got := in.take(); got != nil {
		t.Fatalf("take() = %+v, want nil: the UI already got it as an event", got)
	}
	in.captured(nil) // never panics
}
