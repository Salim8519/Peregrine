# 0027 — Update check falls back to the web release page

- Status: accepted
- Date: 2026-12-12

## Context
The update check (ADR 0020) asks `api.github.com/repos/Salim8519/Peregrine/releases/latest`.
Without a login GitHub allows 60 API requests an hour per IP address, shared by every
program on that connection. Behind a shared IP (carrier NAT, an office, a VPN) or after
another tool used the allowance up, GitHub answers 403 and "Check now" said "Couldn't check
for updates. Are you connected to the internet?", which was wrong and hid real updates.
This happened on the maintainer's own machine on 2026-12-12.

## Decision
- When the API answer is anything but a valid release (403, 429, 5xx, odd JSON), the check
  asks `https://github.com/Salim8519/Peregrine/releases/latest` with a HEAD request and does
  not follow the redirect. That page is not under the API limit and redirects to the newest
  published release's tag page.
- Only a redirect to `https://github.com/Salim8519/Peregrine/releases/tag/vX.Y.Z` with a plain
  version is accepted; anything else (no releases, another repo or host, a pre-release tag,
  extra path or query) is a bad response. No body is read. The release-page link is still
  built by the app from the version.
- Same request hygiene as the API call: fixed `User-Agent`, no cookies, no query, no IDs,
  through the user's proxy setting. A network error or cancel does not trigger the fallback
  twice over: the fallback runs once per check.
- A checker pointed at a custom API URL (tests) never falls back to the real github.com.

## Alternatives considered
- Ask our website (`/api/dl`): one more service in the path (ADR 0020 already rejected it).
- Use the web page only: the API's JSON states draft and pre-release explicitly; keep it first.
- Only change the error text: the check would still miss updates for people on shared IPs.

## Consequences
- The check now talks to `github.com` as well as `api.github.com`, both GitHub, both only
  when the check runs. PRIVACY.md and SECURITY-MODEL.md (T24) say so.
- If GitHub changes the redirect target format, the fallback fails safely (bad response)
  and the API path still works.
