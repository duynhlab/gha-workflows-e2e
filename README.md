# gha-workflows-e2e

A minimal Go service that calls the shared workflows in
[`duynhlab/gha-workflows`](https://github.com/duynhlab/gha-workflows) exactly
as the application repositories do. It has two jobs:

1. Show the proposed branch model (`dev` + `main`) running end to end.
2. Reproduce, with run logs as evidence, the high-severity findings of the
   2026-12-16 review of `gha-workflows`.

The findings below were reproduced with `gha-workflows` pinned at `33b9ec6`,
the SHA the 13 application repositories used on 2026-12-16. All of them are
fixed in `gha-workflows` #165–#168, and the workflows here now pin `b585c49`.
The **Fixed** column shows the same check after the fix. Bump the pin here
first for any later library change, and check that no row reproduces again.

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

| ID | Finding | How it reproduces | Evidence | Fixed |
|---|---|---|---|---|
| H1 | The library calls its own composites at `@main` | Any `go-check`, `gitleaks` or `notify` job: *Set up job* logs `Download action repository 'duynhlab/gha-workflows@main'`, although the caller pins a SHA | [Run 49734609947](https://github.com/duynhlab/gha-workflows-e2e/actions/runs/49734609947): four jobs log `gha-workflows@main` | 4× `gha-workflows@3d6670a…`, 0× `@main` ([49757868630](https://github.com/duynhlab/gha-workflows-e2e/actions/runs/49757868630)) |
| H2 | Test jobs inherit publish permissions | `build.yml` grants `id-token: write` and `packages: write`; the `Test` job summary shows `ACTIONS_ID_TOKEN_REQUEST_URL` set | [Run 49743675257](https://github.com/duynhlab/gha-workflows-e2e/actions/runs/49743675257) (push to `dev`), `go-check / Test`: `ACTIONS_ID_TOKEN_REQUEST_URL set=yes`, `ACTIONS_ID_TOKEN_REQUEST_TOKEN set=yes` | `set=no` in the same job of `build.yml` ([49757868630](https://github.com/duynhlab/gha-workflows-e2e/actions/runs/49757868630)) |
| H3 | The scanned image is not the pushed image | `docker-build` scans a single-platform `--load` image, then rebuilds `linux/amd64,linux/arm64` and pushes; arm64 is never scanned | [Run 49750862949](https://github.com/duynhlab/gha-workflows-e2e/actions/runs/49750862949) (`v0.1.0`): the pre-push scan reads the `--load` image `7094333…`; the push is the amd64+arm64 list `06aa4f6…`; `trivy-report` scans that list, which Trivy resolves to the runner's amd64. arm64 is never scanned | Only `--platform linux/amd64` is built, the platform the gate scans |
| H4 | `latest` is published on a tag | After `v0.1.0`, `ghcr.io/duynhlab/gha-workflows-e2e/gha-workflows-e2e:latest` has the digest of `0.1.0` | [Run 49750862949](https://github.com/duynhlab/gha-workflows-e2e/actions/runs/49750862949): `latest`, `0.1`, `0.1.0` and `sha-cc696ea` are all pushed as `06aa4f6…` | `v0.1.1` pushed only `0.1.1` and `0.1` ([49760673276](https://github.com/duynhlab/gha-workflows-e2e/actions/runs/49760673276)); `latest` still holds the `v0.1.0` digest |
| H5 | Gitleaks prints the secret in clear text | A PR adding a made-up key: the job log and summary show the full value (no `--redact`) | #4 (left open on purpose): the gitleaks log prints the full value on the `Finding:` and `Secret:` lines | `Finding:` and `Secret:` show `REDACTED`; the key occurs 0 times in the log |
| H5′ | `sha-<short>` moves on the tag build | The digest of `sha-<short>` before and after pushing the tag differs | `sha-cc696ea` was `d565746…` after the `main` build ([49749909652](https://github.com/duynhlab/gha-workflows-e2e/actions/runs/49749909652)) and `06aa4f6…` after the tag build, same commit. The `created` and `version` labels differ, so the digest does; the signature from the `main` build now sits on a digest no tag points to | `sha-a913f07` is `0f8276b…` before and after `v0.1.1`, the digest cosign signed |
| M2 | `validate-pr` skipped PRs into `dev` and rejected `dev` → `main` | Open a PR into `dev`, then the promotion PR | #3: skipped; #6 at `33b9ec6`: `Source branch 'dev' does not match`. | #7 and #6 pass |
| G1 | Gitleaks on push scanned every branch | Push to `dev` while #4 is open | [Run 49743675257](https://github.com/duynhlab/gha-workflows-e2e/actions/runs/49743675257): finding on commit `40b102b`, which only #4 holds (gitleaks runs `git log --all` without `--log-opts`) | Push builds pass while #4 is open |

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
| `SONAR_TOKEN` | `sonar` | A SonarQube Cloud token for the **US** region (`sonarqube.us`); the project `duynhlab_gha-workflows-e2e` has Automatic Analysis off |
| `SLACK_BOT_TOKEN` | `pr-checks`, `notify` | Posts to the same channel as the application repositories |
| `GSHEET_CLIENT_EMAIL`, `GSHEET_PRIVATE_KEY` | `trivy-report`, `notify` | Writes to the same sheet as the application repositories |

