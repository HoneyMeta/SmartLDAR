# Contributing to SmartLDAR

Thank you for helping. This page explains how to set up a development environment, which rules and checks apply,
and how pull requests are handled.

## Before you start

- **Bugs:** open an issue with the version, how SmartLDAR was deployed, and steps to reproduce.
- **Features and larger changes:** open an issue first and describe the LDAR problem (which standard, which step of
  the programme, who does the work). Agreeing on the approach before you write code saves both sides time.
- **Security problems:** do not open a public issue; see [SECURITY.md](SECURITY.md).
- **Code of conduct:** [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) applies to all project spaces.

## Contributor License Agreement

SmartLDAR is dual-licensed (AGPL-3.0-or-later and commercial, see [COMMERCIAL-LICENSE.md](COMMERCIAL-LICENSE.md)).
Before we can merge your first pull request you sign the [Individual CLA](CLA.md) once: the CLA Assistant bot posts
a comment on your pull request, and you reply with the sentence it shows. You keep the copyright in your
contribution; the CLA allows HoneyMeta to distribute it under the AGPL and under commercial terms.

## Development setup

Requirements: Go 1.26, Node.js 22 with pnpm 10, PostgreSQL 14 or later (CI uses 17), Git. For the mobile app:
Flutter with Dart 3.10 or later and the Android SDK.

```bash
# 1. Web UI: the server embeds the build output (server/internal/webui/dist)
cd web
pnpm install
pnpm build

# 2. Server: a database, a first organization with an administrator, optional demo data
cd ../server
export SMARTLDAR_DB_URL='postgres://smartldar:PASSWORD@127.0.0.1:5432/smartldar?sslmode=disable'
export SMARTLDAR_ADMIN_PASSWORD='a password for the new administrator'
go run ./cmd/smartldar admin create -org "Test organization" -kind agency -user admin
go run ./cmd/smartldar seed-demo        # fictional enterprise, points, detections, repairs, demo users
go run ./cmd/smartldar serve            # http://127.0.0.1:18650

# 3. Web UI with hot reload (in another terminal): http://127.0.0.1:5174, API proxied to :18650
cd web
pnpm dev
```

The database schema is created and upgraded when the server starts. AI features stay off until you set
`SMARTLDAR_AI_BASE_URL` and `SMARTLDAR_AI_MODEL` (any OpenAI-compatible endpoint, including a self-hosted model). All
settings are read from environment variables; see `server/internal/config/config.go`. The mobile app is described in
[mobile/README.md](mobile/README.md).

## Project layout

| Path | Contents |
|---|---|
| `server/cmd/smartldar/` | the single executable: `serve`, `admin`, `db`, `backup`/`restore`, `audit verify`, `seed-demo`, `mcp`, `pack` and more |
| `server/internal/api/` | HTTP API, MCP endpoint, sign-in and sessions |
| `server/internal/meta/` | entity registry and generic create, read, update and delete with data scope |
| `server/internal/ldar/` | LDAR workflow: points and groups, tasks, detections, repairs, compliance self-check, accounting runs |
| `server/internal/emission/` | emission accounting engine (HJ 1230 amendment), with golden test cases |
| `server/internal/report/` | ledgers (Excel) and the annual report (Word, PDF through LibreOffice) |
| `server/internal/agent/`, `ai/`, `kb/` | AI assistant, drafts waiting for confirmation, model gateway, knowledge base |
| `server/internal/db/migrations/` | database migrations, applied in order at start |
| `server/params/` | legal parameter library: national standards and the provincial standard packs |
| `web/` | web UI (Vue 3, Element Plus, ECharts) |
| `mobile/` | field app (Flutter): offline tasks, instrument connections, signed records |
| `deploy/` | Dockerfile and Docker Compose |
| `docs/` | design notes, instrument protocols, mobile API, provincial standards research, performance |
| `eval/` | evaluation set and tools for automatic point marking |

## Rules

These hold for every contribution. Reviewers check them; CI checks the ones it can.

- **AI red lines.** AI never creates or changes detection values, detection times, detectors, instrument IDs or
  calibration and instrument-check data. Key fields that AI proposes (for example points found by automatic
  marking) are confirmed by a person one item at a time; do not add a "confirm all" for them. Do not describe the
  emission or tax features as a way to pay less tax.
- **Legal parameters.** Every value in `server/params/` names its standard and clause. A value that has not been
  checked against the original text goes into `pending`, where it is shown but never applied. Add a test for each
  new value or rule.
- **Migrations.** Never edit a migration that has been released: the server refuses to start when an applied
  migration's checksum changes. Add a new numbered file instead.
- **Clean room.** Do not copy code, data, photos, report templates or logos from other LDAR products or from
  customer projects.
- **Dependencies.** Only permissive licenses (MIT, BSD, Apache-2.0, ISC, 0BSD) for anything that ships. When you add
  or update a dependency, update [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md).
- **Languages.** The interface is Chinese first. Every user-facing string in the web UI also needs an English
  translation; `node tests/i18n-check.mjs` fails when one is missing.
- **Style.** Go code is formatted with `gofmt` and passes `go vet`. TypeScript passes `vue-tsc`.

## Tests

```bash
# Server: unit tests, emission golden cases, parameter boundaries, API and cross-organization access,
# AI with a fake model. The API tests create and drop a database named smartldar_test.
# Set SMARTLDAR_TEST_DB=smartldar_test_xyz to run two suites side by side.
cd server
gofmt -l .
go vet ./...
SMARTLDAR_TEST_ADMIN_DB_URL='postgres://postgres:PASSWORD@127.0.0.1:5432/postgres?sslmode=disable' go test ./... -count=1

# Web: type check, build, translations
cd web && pnpm build && cd .. && node tests/i18n-check.mjs

# Mobile
cd mobile && flutter analyze && flutter test
```

`SMARTLDAR_TEST_ADMIN_DB_URL` must point to a role that can create databases, and `SMARTLDAR_DB_URL` (as in the
setup above) names the role that will own the test database. Without both, the API tests are skipped.
For performance work, `smartldar seed-perf` and `smartldar perf-probe` reproduce the measurements in
[docs/performance.md](docs/performance.md).

## Pull requests

- Keep a pull request to one change. Describe the problem, what you changed, and how you tested it.
- Add or update tests, and update the documentation when behavior changes.
- CI (server and web) must pass before review.
- A maintainer reviews within about a week. We may ask for changes, or explain why a change does not fit the
  project.
