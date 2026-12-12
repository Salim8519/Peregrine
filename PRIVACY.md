# Privacy policy

Peregrine has no accounts, no ads, no telemetry and no analytics. It does not collect,
store or send any information about you to the Peregrine project or anyone else.

## What Peregrine connects to

- **Your downloads.** Peregrine connects to the servers of the links you give it (by hand,
  from the clipboard or from the browser extension). For video sites it runs the bundled
  yt-dlp, which contacts that site the same way. These servers see what any web download
  shows them: your IP address and the request.
- **The update check (can be turned off).** About once a day the desktop app asks GitHub
  (`api.github.com`, or the `github.com` release page when the API is busy) which Peregrine
  release is the newest. The request carries no cookies,
  no IDs and nothing about you or your downloads; GitHub sees your IP address. Turn it off
  in Settings → *Check for new versions automatically*. Nothing is ever downloaded or
  installed automatically.
- **Nothing else.** The browser extension talks only to the Peregrine app on your own
  computer (Native Messaging); the app's local API listens on `127.0.0.1` only.

## What stays on your computer

Your download list, settings and history are stored only on your computer, in your user
profile. Uninstalling Peregrine and deleting its data folder removes them.

## Third parties

When you download something, the site you download from and GitHub (for the update check
and when you download Peregrine itself) apply their own privacy policies:
[GitHub Privacy Statement](https://docs.github.com/site-policy/privacy-policies/github-general-privacy-statement).

## Questions

Open an issue at <https://github.com/Salim8519/Peregrine/issues>.
