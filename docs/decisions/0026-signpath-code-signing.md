# 0026 — Windows code signing through SignPath Foundation

- Status: accepted
- Date: 2026-11-23

## Context
Windows builds are unsigned, so SmartScreen warns on every first launch (ADR 0008, SPEC).
The SPEC already names SignPath, which signs open-source projects for free with a
certificate issued to SignPath Foundation. To apply, the project must publish a
"Code signing policy" (the SignPath line, team roles, a privacy statement) on its home page
and download page, and the download page must mention SignPath Foundation.

## Decision
- Apply to SignPath Foundation for Windows Authenticode signing.
- `CODE-SIGNING-POLICY.md` holds the policy: only binaries built from this repo by the
  Release workflow on GitHub-hosted runners are signed; bundled third-party programs
  (yt-dlp, FFmpeg, Deno) are shipped unchanged and unsigned by us; every signing request is
  approved by hand; team roles and MFA are listed.
- `PRIVACY.md` is the app's privacy policy. The update check (ADR 0020) is on by default, so
  the policy describes it and how to turn it off instead of claiming "no network traffic".
- The website footer, the download section, the README and the release notes link both.
- The signing step in `release.yml` (sign `Peregrine.exe` and `peregrine-host.exe`, build
  the NSIS installer from the signed files, then sign the installer) is added once SignPath
  approves the project and gives us an organization ID, project and policy slugs.

## Alternatives considered
- Certum open-source certificate: about 25–50 EUR a year plus a smart card, and signing
  would need the card, not CI.
- Azure Trusted Signing: paid monthly and limited to some countries.
- Self-signed certificate: Windows does not trust it, so it removes no warning.

## Consequences
- The publisher shown by Windows will be "SignPath Foundation", not the project name.
- SmartScreen reputation still has to build up over the first downloads after signing starts.
- Every release needs a manual approval in SignPath before it is published.
- macOS notarization still needs a paid Apple Developer account; it is not covered here.
