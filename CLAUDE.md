# Traefik Proxmox Provider

A Traefik plugin that uses one or more Proxmox VE endpoints as a provider for dynamic configuration.

## Documentation

`README.md` describes the behaviour of this branch for users, including the section "About This Fork". When a change alters behaviour, configuration or log output, update `README.md` and `CHANGELOG.md` in the same commit.

## Project structure

- `provider/provider.go` — main plugin logic: polling, endpoint scanning, and Traefik dynamic config generation
- `provider/middleware.go` — HTTP middleware builder functions
- `provider/middleware_test.go` — tests for middleware builders and middleware-related config generation
- `provider/multi_endpoint_test.go` — tests for multiple Proxmox endpoints and fallback naming
- `internal/client.go` — Proxmox API HTTP client
- `internal/models.go` — shared data types and label parsing

## Current branch context

This working tree combines two feature lines on top of `main`:

- multiple Proxmox endpoints
- middleware creation from Proxmox VM or container labels

The current integration branch is `integration/main-2026-12`. It is `integration/pr41-pr56` with upstream `main` as of 2026-12-01 (`f56f6f8`) merged in: multiple routers per service (#55), DHCP container IPs (#53), extended healthcheck options (#51), and the Go toolchain bump from #60. `integration/pr41-pr56` is the earlier state, based on upstream `main` of 2026-02-03.

From upstream PR #48 only items 1 to 4 are included (no default router priority, sorted names, `strconv.ParseBool` for `traefik.enable`, TLS domain pattern compiled once). Not included: VMID suffixes for router and service names, the offline-node filter, dotted-name warnings, multi-IP fanout, typed client errors, and its logging gate, which this branch solves through `internal.Infof`.

Upstream PR #59 is deliberately not included. It works around a plugin load panic that appeared with Traefik v3.7.17 (built with Go 1.27, Yaegi v0.16.1). Traefik fixed the cause by moving to Yaegi v0.16.3 in v3.7.18 and v3.8.0, so the workaround is not needed there. The PR also changes `stringToBool` so that `false`, `0`, `no` and `off` return an error, which this branch does not want.

## Key constraints

- **Yaegi runtime**: the plugin runs inside Traefik's Yaegi Go interpreter.
- **Standard library first**: avoid dependencies or patterns that are likely to break in Yaegi.
- **Logging**: `internal.Infof` for informational messages, `log.Printf` for warnings and errors. See the Logging section below.
- **Config compatibility**: the legacy single-endpoint config must keep working when `nodes` is not set.

## Multiple endpoint support

When `nodes` is configured, the provider polls multiple standalone Proxmox endpoints and merges the discovered services into one Traefik dynamic configuration.

Important behavior:

- flat single-endpoint config remains supported for backward compatibility
- unreachable endpoints are skipped and retried on the next poll
- if all endpoints fail, the provider keeps the previous configuration instead of replacing it with an empty one
- auto-generated fallback router and service IDs are prefixed with the endpoint name in multi-endpoint mode to reduce collisions

## Middleware support

Middlewares are defined through labels in the Proxmox VM or container description:

```text
traefik.http.middlewares.<name>.<type>.<field>=<value>
```

The provider scans for `traefik.http.middlewares.*` labels, groups them by middleware name and type, and builds Traefik middleware objects in `provider/middleware.go`.

Supported middleware families in the current implementation include:

- AddPrefix
- StripPrefix
- StripPrefixRegex
- ReplacePath
- ReplacePathRegex
- RedirectRegex
- RedirectScheme
- Chain
- BasicAuth
- DigestAuth
- ForwardAuth
- Headers
- IPAllowList
- IPWhiteList
- RateLimit
- InFlightReq
- Buffering
- CircuitBreaker
- Compress
- ContentType
- Errors
- PassTLSClientCert
- Retry

## Notes for future changes

- Router and service fallback names are endpoint-prefixed only for auto-generated names in multi-endpoint mode.
- Explicit router, service, and middleware names from labels are still global and can collide across endpoints.
- Changes around config generation should be checked against both middleware and multi-endpoint tests.
- Upstream tests call `generateConfiguration(servicesMap)`. Here the function takes cluster maps and a multi-endpoint flag, so tests taken from upstream need that adaptation.

## Logging

Traefik logs a plugin's standard output at debug level and its standard error at error level. `log.Printf` always writes to standard error under Yaegi.

- Use `internal.Infof` for messages that do not report a problem. It goes through `fmt.Printf`, which Yaegi binds to the output Traefik assigns to the plugin.
- Keep `log.Printf` for warnings and errors, and for the one-time `Connected to Proxmox VE …` message, which should stay visible at Traefik's default log levels.
- Do not write to `os.Stdout` or `os.Stderr` directly, and do not use `log.New(os.Stdout, …)`. Under Yaegi these bypass Traefik's logger and end up in the container output, unless Traefik runs with `YAEGI_SPECIAL_STDIO=true`.

To check the split, run `yaegi test github.com/NX211/traefik-proxmox-provider/provider` with standard output and standard error captured separately: `Created …` lines belong in the first, `WARN:` and `Error …` lines in the second.

## Build and test

```bash
make test
make lint
make yaegi_test
make vendor
```

If local Go tooling is missing, at least verify the branch state, changed call sites, and merge behavior before pushing the branch for CI validation.

Run `make yaegi_test` with the Yaegi version of the target Traefik release (v0.16.3 for Traefik v3.7.18 and v3.8.0). The target only loads the root package; `yaegi test` on `…/provider` and `…/internal` runs the package tests under the interpreter as well.
