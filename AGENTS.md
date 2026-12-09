# AGENTS.md

Repo-specific guidance for this repository.

## Shared guidance

Use `bin/AGENTS.md` for shared skills and cross-repository defaults.

## Accepted design

Read the [accepted-design index](docs/agents/accepted-design.md) and the relevant
area files before proposing a change or recording a finding. Apply each decision
to its documented scope and record owner-agreed choices in the owning area file.

## What this repo is

- Small Go HTTP service serving a website from embedded templates and content.
- Ruby acceptance test harness under `test/`.
- Build/test automation comes from the `bin/` submodule and root `Makefile`.

## First steps

1. Ensure the `bin/` submodule is present before using Make targets. Use
   `make submodule` once the shared checkout is present; see `bin/AGENTS.md`
   for fresh-clone bootstrap details.

2. Install dependencies:

```sh
make dep
```

3. Prefer repo-defined commands:

```sh
make help
```

## Commands that matter

- `make dep` installs Go deps and Ruby gems.
- `make lint` runs Go lint plus Ruby lint.
- `make build` builds the binary as `./web`.
- `make dev` runs the service with `file:test/.config/server.yaml`.
- `make features` runs the primary Cucumber acceptance suite.
- `make benchmarks` runs the `@benchmark` Cucumber scenarios.
- `make sec` runs security checks.
- `make coverage` generates coverage artifacts under `test/reports/`.

Use `make dev` for local runtime work through the repository command surface.

## Architecture

- CLI entrypoint: `main.go`
- Server wiring: `internal/cmd`
- Config wrapper: `internal/config`
- Health registrations and observers: `internal/health`
- Site feature composition: `internal/site`

The service is assembled with `go-signal/v2`.

Common pattern:

- Each feature exposes `var Module = signal.Module(...)`.
- Constructors use `signal.Constructor(...)`.
- Route registration usually uses `signal.Register(Register)`.

Page routes use `go-service/v3/net/http/mvc`. Register a typed `mvc.Action`
with the controller in its `Handle` field. Use the full view for GET and the
partial view for PUT. See the [home page routes](internal/site/root/route/route.go).

Embedded assets live in `internal/site/site.go` and include:

- layout templates
- page templates
- `internal/site/books/repository/books.yaml`

`robots.txt` is served from `internal/site/robots`.

## Config and local runtime

- Dev config: `test/.config/server.yaml`
- Dev/test HTTP address: `tcp://:11000`
- `make dev` runs with `-config file:test/.config/server.yaml`

The acceptance harness uses `test/nonnative.yml` and starts:

- command: `server`
- parameters: `-config file:.config/server.yaml`
- base URL: `http://localhost:11000`

## CI truth

CircleCI is the source of truth for required checks. The main service build job runs:

- `make clean && make dep`
- `make lint`
- `make sec`
- `make features`
- `make benchmarks`
- `make analyse`
- `make coverage`
- `make codecov-upload`

The non-`master` workflow also runs:

- `make platform=amd64 test-docker`
- `make platform=arm64 test-docker`
- `make sync push`

The `master` workflow also runs versioning, Docker release/manifest, and deploy
jobs.

## Gotchas

- `bin/` is a required submodule; stale or missing checkout breaks many targets.
- Some Make targets expect external tools on `PATH`; run them through the
  repository targets instead of invoking those tools directly.
- Field alignment only targets packages listed in `.gofa` (`internal` here).
