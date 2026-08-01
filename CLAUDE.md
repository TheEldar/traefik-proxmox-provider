# Traefik Proxmox Provider

A Traefik plugin that uses one or more Proxmox VE endpoints as a provider for dynamic configuration.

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

The integration branch used locally is `integration/pr41-pr56`.

## Key constraints

- **Yaegi runtime**: the plugin runs inside Traefik's Yaegi Go interpreter.
- **Standard library first**: avoid dependencies or patterns that are likely to break in Yaegi.
- **Logging**: the current code uses `log.Printf`.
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

## Build and test

```bash
make test
make lint
make yaegi_test
make vendor
```

If local Go tooling is missing, at least verify the branch state, changed call sites, and merge behavior before pushing the branch for CI validation.
