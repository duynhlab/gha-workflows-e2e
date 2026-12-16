# gha-workflows-e2e

A minimal Go service that calls the shared workflows in
[`duynhlab/gha-workflows`](https://github.com/duynhlab/gha-workflows) exactly
as the application repositories do. It has two jobs:

1. Show the proposed branch model (`dev` + `main`) running end to end.
2. Reproduce, with run logs as evidence, the high-severity findings of the
   2026-12-16 review of `gha-workflows`.

The workflows pin `gha-workflows` at `33b9ec6`, the SHA the 13 application
repositories used on 2026-12-16. Once a fix lands in the library, bump the pin
here first and check that the matching row below stops reproducing.

## Branches

| Branch | Role | Merged by | Builds |
|---|---|---|---|
| `dev` (default) | Integration | Squash merge of `feat/*`, `fix/*`, … | `sha-<short>` |
| `main` | Release | Merge commit from the `dev` → `main` promotion PR; hotfix | `X.Y.Z`, `X.Y` from a `vX.Y.Z` tag |

A hotfix branches from `main`, is tagged as a patch, then merged back into
`dev`.

## The service

`GET /healthz` and `GET /hello?name=…` on `:8080`.

```bash
go test -race ./...
go test -tags=integration ./...
docker build -t gha-workflows-e2e . && docker run --rm -p 8080:8080 gha-workflows-e2e
```

`internal/ciprobe` has no production code. Its test writes to the job log and
summary which credentials a `go test` process can see (evidence for H2). It reports
whether each variable is set, never its value, and never requests a token.

## Findings reproduced here

| ID | Finding | How it reproduces | Evidence |
|---|---|---|---|
| H1 | The library calls its own composites at `@main` | Any `go-check`, `gitleaks` or `notify` job: *Set up job* logs `Download action repository 'duynhlab/gha-workflows@main'`, although the caller pins a SHA | _pending_ |
| H2 | Test jobs inherit publish permissions | `build.yml` grants `id-token: write` and `packages: write`; the `Test` job summary shows `ACTIONS_ID_TOKEN_REQUEST_URL` set | _pending_ |
| H3 | The scanned image is not the pushed image | `docker-build` scans a single-platform `--load` image, then rebuilds `linux/amd64,linux/arm64` and pushes; arm64 is never scanned | _pending_ |
| H4 | `latest` is published on a tag | After `v0.1.0`, `ghcr.io/duynhlab/gha-workflows-e2e/gha-workflows-e2e:latest` has the digest of `0.1.0` | _pending_ |
| H5 | Gitleaks prints the secret in clear text | A PR adding a made-up key: the job log and summary show the full value (no `--redact`) | _pending_ |
| H5′ | `sha-<short>` moves on the tag build | The digest of `sha-<short>` before and after pushing the tag differs | _pending_ |

The made-up key in the H5 pull request is random text; it is not a credential
for any service. That pull request is never merged.

## Differences from an application repository

- `docker-build`, `docker-sign`, `trivy-report` and `release-binary` run when
  `sonar` failed, so the image findings reproduce before `SONAR_TOKEN` exists
  here. A job's default `success()` also looks at failed jobs further up the
  chain, so each one needs its own condition.
- `go test` runs with `-v`, so the ciprobe result (H2) is in the job log.
- The integration command covers `./internal/...` (there is no repository
  layer).

## Secrets

Until these exist, `sonar` and `notify` fail; everything else runs.

| Secret | Used by | Note |
|---|---|---|
| `SONAR_TOKEN` | `sonar` | Create the SonarCloud project `duynhlab_gha-workflows-e2e` first and turn Automatic Analysis off |
| `SLACK_BOT_TOKEN` | `pr-checks`, `notify` | Posts to the same channel as the application repositories |
| `GSHEET_CLIENT_EMAIL`, `GSHEET_PRIVATE_KEY` | `trivy-report`, `notify` | Writes to the same sheet as the application repositories |
