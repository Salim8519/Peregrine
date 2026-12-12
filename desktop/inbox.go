package main

import (
	"sync"

	"github.com/Salim8519/Peregrine/internal/api"
)

// captureInbox keeps a link captured before the web UI is listening. When the browser
// starts the app for a download, the link arrives about two seconds after launch, before
// the UI has loaded and subscribed to events, so its "capture" event reached nobody: the
// window opened with no add dialog. The UI calls TakeEarlyCapture once it is subscribed;
// from then on links reach it as events and the inbox stays empty.
type captureInbox struct {
	mu      sync.Mutex
	uiReady bool
	early   *api.Capture // newest link seen before the UI was ready
}

// captured records c if the UI is not listening yet. The newest link wins, as it does for
// links that arrive while the add dialog is open.
func (in *captureInbox) captured(c *api.Capture) {
	if c == nil {
		return
	}
	in.mu.Lock()
	defer in.mu.Unlock()
	if !in.uiReady {
		cp := *c
		in.early = &cp
	}
}

// take marks the UI as listening and hands over the early link, once.
func (in *captureInbox) take() *api.Capture {
	in.mu.Lock()
	defer in.mu.Unlock()
	in.uiReady = true
	c := in.early
	in.early = nil
	return c
}

// TakeEarlyCapture is called by the UI after it subscribes to events: it returns a link
// that arrived while the UI was still loading (nil if none).
func (a *App) TakeEarlyCapture() *api.Capture { return a.inbox.take() }
