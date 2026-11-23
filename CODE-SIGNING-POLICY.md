# Code signing policy

Free code signing provided by [SignPath.io](https://about.signpath.io/), certificate by
[SignPath Foundation](https://signpath.org/).

This applies to the Windows builds of Peregrine (the installer, `Peregrine.exe` and
`peregrine-host.exe`) once the SignPath Foundation signing is active. Until then, Windows
builds are unsigned (see [Install](README.md#install)).

## What gets signed

- Only programs built from this repository's source code, by the
  [Release workflow](.github/workflows/release.yml) on GitHub-hosted runners. Nothing built
  on a personal computer is ever signed.
- Bundled third-party programs (yt-dlp, FFmpeg, Deno) are **not** signed with our
  certificate. They are shipped unchanged, pinned to an exact version and checked against
  their published SHA-256 sums during the build (see
  [ADR 0013](docs/decisions/0013-video-sites-yt-dlp.md) and
  [ADR 0022](docs/decisions/0022-deno-for-youtube.md)).
- Every release also carries `SHA256SUMS.txt` and a GitHub build-provenance attestation
  (`gh attestation verify <file> -R Salim8519/Peregrine`).

## Team roles

| Role | Who |
|---|---|
| Committers and reviewers | [Salim Alsenani (@Salim8519)](https://github.com/Salim8519) |
| Approvers | [Salim Alsenani (@Salim8519)](https://github.com/Salim8519) |

- **Committers** may change the source code without further review.
- **Reviewers:** every change from anyone outside the team (for example a pull request) is
  reviewed by a committer before it is merged.
- **Approvers:** every signing request is approved by hand, release by release.

All team members use multi-factor authentication on GitHub and SignPath.

## Privacy

This program will not transfer any information to other networked systems unless
specifically requested by the user or the person installing or operating it, with one
exception that can be turned off: a small daily check for a newer version. The details
are in the [privacy policy](PRIVACY.md).

## Reporting misuse

If you think a file signed with this certificate is malicious or was not built from this
repository, report it as described in [SECURITY.md](SECURITY.md) and to
[SignPath Foundation](https://signpath.org/).
