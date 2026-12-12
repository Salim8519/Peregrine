package update

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

const wantTagPage = "https://github.com/Salim8519/Peregrine/releases/tag/"

// redirect serves the web "latest release" page: a redirect to the newest tag's page.
func redirect(t *testing.T, status int, location string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ua := r.Header.Get("User-Agent"); ua != "Peregrine-update-check" {
			t.Errorf("User-Agent = %q", ua)
		}
		if r.URL.RawQuery != "" || r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
			t.Errorf("request carries extra data: %q %v", r.URL.RawQuery, r.Header)
		}
		if location != "" {
			w.Header().Set("Location", location)
		}
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// Bug: GitHub's API allows 60 requests an hour per IP without a login. Behind a shared
// connection (or after other tools used it up) the API answers 403 and "Check now" said
// "are you connected to the internet?". The web release page has no such limit.
func TestCheckFallsBackToWebPageWhenAPIRefuses(t *testing.T) {
	for _, status := range []int{403, 429, 500} {
		api := serve(t, status, `{"message":"API rate limit exceeded"}`)
		web := redirect(t, http.StatusFound, wantTagPage+"v0.6.0")
		r, err := Checker{URL: api.URL, WebURL: web.URL, Current: "0.5.8"}.Check(context.Background())
		if err != nil {
			t.Fatalf("HTTP %d: err = %v", status, err)
		}
		if !r.Newer || r.Latest != "0.6.0" || r.URL != wantTagPage+"v0.6.0" {
			t.Fatalf("HTTP %d: result = %+v", status, r)
		}
	}
}

func TestCheckWebPageRejectsOddRedirects(t *testing.T) {
	cases := map[string]struct {
		status   int
		location string
	}{
		"no releases": {302, "https://github.com/Salim8519/Peregrine/releases"},
		"other repo":  {302, "https://github.com/evil/Peregrine/releases/tag/v9.0.0"},
		"other host":  {302, "https://evil.example/Salim8519/Peregrine/releases/tag/v9.0.0"},
		"prerelease":  {302, wantTagPage + "v9.0.0-rc1"},
		"junk after":  {302, wantTagPage + "v9.0.0/../../x"},
		"query":       {302, wantTagPage + "v9.0.0?x=1"},
		"no redirect": {200, ""},
		"no location": {302, ""},
		"web refused": {429, ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			api := serve(t, 403, `{}`)
			web := redirect(t, c.status, c.location)
			_, err := Checker{URL: api.URL, WebURL: web.URL, Current: "0.5.8"}.Check(context.Background())
			if !errors.Is(err, ErrBadResponse) {
				t.Fatalf("err = %v, want ErrBadResponse", err)
			}
		})
	}
}

// A test (or any caller) that points the API at its own server never falls back to the
// real github.com unless it also names a web URL.
func TestCheckNoFallbackForCustomAPIURL(t *testing.T) {
	api := serve(t, 403, `{}`)
	c := Checker{URL: api.URL, Current: "0.5.8"}
	if got := c.webURL(); got != "" {
		t.Fatalf("webURL() = %q, want none", got)
	}
	if got := (Checker{}).webURL(); got != LatestWebURL {
		t.Fatalf("default webURL() = %q, want %q", got, LatestWebURL)
	}
}
