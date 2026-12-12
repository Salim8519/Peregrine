// Package update checks whether a newer Peregrine release exists (ADR 0020).
//
// It only reads the latest release's version from GitHub and compares it with the running
// version: from the release API, or, when the API refuses (its limit is 60 requests an hour
// per IP without a login), from where github.com's "latest release" page redirects to. It never downloads or installs anything: the user opens the release page in the
// browser. Nothing about the user is sent — the request carries only a generic User-Agent.
package update

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Repo is the GitHub repository releases are published to.
const Repo = "Salim8519/Peregrine"

// LatestURL is the GitHub API endpoint for the latest published (non-draft, non-prerelease) release.
const LatestURL = "https://api.github.com/repos/" + Repo + "/releases/latest"

// LatestWebURL is the web page for the latest release. It redirects to that release's tag
// page and is not subject to the API's per-IP limit.
const LatestWebURL = "https://github.com/" + Repo + "/releases/latest"

// tagPage is where release pages live; the version is the last path segment.
const tagPage = "https://github.com/" + Repo + "/releases/tag/"

// maxBody caps how much of the API response we read (a release JSON is a few KB).
const maxBody = 1 << 20

// Result is the outcome of one check.
type Result struct {
	Current   string    `json:"current"`
	Latest    string    `json:"latest"`
	Newer     bool      `json:"newer"`
	URL       string    `json:"url"` // release page, built locally from the version, never taken from the response
	CheckedAt time.Time `json:"checkedAt"`
}

// Checker asks the release API for the latest version.
type Checker struct {
	Client  *http.Client // nil: http.DefaultClient
	URL     string       // "" : LatestURL
	WebURL  string       // fallback page; "" : LatestWebURL, but only when URL is "" too
	Current string       // the running version, e.g. "0.4.1"
}

// webURL is the fallback to ask when the API fails, or "" for none. A caller that points
// URL at its own server (tests) never falls back to the real github.com by accident.
func (c Checker) webURL() string {
	if c.WebURL != "" || c.URL != "" {
		return c.WebURL
	}
	return LatestWebURL
}

// ErrBadResponse means the server answered with something that is not a valid release.
var ErrBadResponse = errors.New("unexpected update server response")

// Check finds the latest release and compares it with c.Current. It asks the release API
// first and the web page when the API fails (refused, rate-limited, odd answer).
func (c Checker) Check(ctx context.Context) (Result, error) {
	client := c.Client
	if client == nil {
		client = http.DefaultClient
	}
	tag, err := c.fromAPI(ctx, client)
	if err != nil {
		web := c.webURL()
		if web == "" || ctx.Err() != nil {
			return Result{}, err
		}
		var werr error
		if tag, werr = fromWeb(ctx, client, web); werr != nil {
			return Result{}, errors.Join(err, werr)
		}
	}
	latest, ok := parse(tag)
	if !ok {
		return Result{}, fmt.Errorf("update check: %w: tag %q", ErrBadResponse, tag)
	}
	v := latest.String()
	return Result{
		Current:   c.Current,
		Latest:    v,
		Newer:     Newer(v, c.Current),
		URL:       tagPage + "v" + v,
		CheckedAt: time.Now(),
	}, nil
}

// fromAPI returns the latest release's tag from the release API.
func (c Checker) fromAPI(ctx context.Context, client *http.Client) (string, error) {
	u := c.URL
	if u == "" {
		u = LatestURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", fmt.Errorf("update check: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Peregrine-update-check")
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("update check: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("update check: %w: HTTP %d", ErrBadResponse, resp.StatusCode)
	}
	var rel struct {
		TagName    string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(&rel); err != nil {
		return "", fmt.Errorf("update check: %w: %v", ErrBadResponse, err)
	}
	if _, ok := parse(rel.TagName); !ok || rel.Draft || rel.Prerelease {
		return "", fmt.Errorf("update check: %w: tag %q", ErrBadResponse, rel.TagName)
	}
	return rel.TagName, nil
}

// fromWeb returns the latest release's tag from where the web page redirects. Only a
// redirect to this repository's tag page with a plain version is accepted; the redirect is
// not followed and no body is read (HEAD).
func fromWeb(ctx context.Context, client *http.Client, u string) (string, error) {
	noFollow := *client
	noFollow.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, u, nil)
	if err != nil {
		return "", fmt.Errorf("update check (web): %w", err)
	}
	req.Header.Set("User-Agent", "Peregrine-update-check")
	resp, err := noFollow.Do(req)
	if err != nil {
		return "", fmt.Errorf("update check (web): %w", err)
	}
	resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther, http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
	default:
		return "", fmt.Errorf("update check (web): %w: HTTP %d", ErrBadResponse, resp.StatusCode)
	}
	tag, ok := strings.CutPrefix(resp.Header.Get("Location"), tagPage)
	if _, valid := parse(tag); !ok || !valid {
		return "", fmt.Errorf("update check (web): %w: redirect is not a release", ErrBadResponse)
	}
	return tag, nil
}

type version [3]int

func (v version) String() string { return fmt.Sprintf("%d.%d.%d", v[0], v[1], v[2]) }

// Only plain release versions are accepted: "1.2.3" or "v1.2.3". The strict form also
// means the release-page URL we build can never contain anything unexpected.
var versionRE = regexp.MustCompile(`^v?(\d{1,5})\.(\d{1,5})\.(\d{1,5})$`)

func parse(s string) (version, bool) {
	m := versionRE.FindStringSubmatch(s)
	if m == nil {
		return version{}, false
	}
	var v version
	for i := range v {
		v[i], _ = strconv.Atoi(m[i+1])
	}
	return v, true
}

// Newer reports whether latest is a higher version than current. A current version that is
// not a plain release (a dev build) never reports an update.
func Newer(latest, current string) bool {
	l, ok1 := parse(latest)
	c, ok2 := parse(current)
	if !ok1 || !ok2 {
		return false
	}
	for i := range l {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}
