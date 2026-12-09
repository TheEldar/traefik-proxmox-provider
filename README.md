# Traefik Proxmox Provider

![Traefik Proxmox Provider](https://raw.githubusercontent.com/nx211/traefik-proxmox-provider/main/.assets/logo.png)

A Traefik provider that automatically configures routing based on Proxmox VE virtual machines and containers.

## About This Fork

This repository is a fork of [NX211/traefik-proxmox-provider](https://github.com/NX211/traefik-proxmox-provider). The maintained branch is `integration/main-2026-12`. It contains upstream `main` as of 2026-12-01 (`f56f6f8`) and the following changes that upstream has not merged:

| Change | Upstream reference | Documented in |
|--------|--------------------|---------------|
| Several standalone Proxmox hosts in one plugin instance | [#56](https://github.com/NX211/traefik-proxmox-provider/pull/56) | [Multiple Proxmox Endpoints](#multiple-proxmox-endpoints) |
| Middlewares defined through labels on the VM/container | [#41](https://github.com/NX211/traefik-proxmox-provider/pull/41) | [Middlewares](#middlewares) |
| No default router priority | [#48](https://github.com/NX211/traefik-proxmox-provider/pull/48), item 1 | [Router Priority](#router-priority) |
| `traefik.enable` parsed like Traefik's own providers | #48, item 2 | [Required Labels](#required-labels) |
| Router and service names processed in sorted order | #48, item 4 | [How It Works](#how-it-works) |
| Informational messages no longer appear as errors in the Traefik log | [#15](https://github.com/NX211/traefik-proxmox-provider/issues/15) | [Logging](#logging) |

Not included:

- Items 5 to 9 of #48: VMID suffixes for router and service names, the offline-node filter, warnings for dotted names, one server per guest address, and the typed client errors. Item 3 (the TLS domain pattern is compiled once) is included; it does not change behaviour.
- [#59](https://github.com/NX211/traefik-proxmox-provider/pull/59), a workaround for the plugin load panic under Traefik v3.7.17. See [Traefik version](#traefik-version).

The fork has no releases of its own and is not listed in the Traefik plugin catalog under its own name. Install it as a local plugin, see [Installing This Fork as a Local Plugin](#installing-this-fork-as-a-local-plugin). The module name stays `github.com/NX211/traefik-proxmox-provider`.

## Features

- Automatically discovers Proxmox VE virtual machines and containers
- Configures routing based on VM/container metadata
- Supports both HTTP and HTTPS endpoints
- Configurable polling interval
- SSL validation options
- Logging configuration
- Full support for Traefik's routing, middleware, and TLS options

## Installation

1. Add the plugin to your Traefik configuration:

```yaml
experimental:
  plugins:
    traefik-proxmox-provider:
      moduleName: github.com/NX211/traefik-proxmox-provider
      version: v0.8.1
```

2. Configure the provider in the same static configuration:

```yaml
# Static configuration
providers:
  plugin:
    traefik-proxmox-provider:
      pollInterval: "30s"
      apiEndpoint: "https://proxmox.example.com"
      apiTokenId: "root@pam!traefik_prod"
      apiToken: "your-api-token"
      apiLogging: "info"
      apiValidateSSL: "true"
```

### Installing This Fork as a Local Plugin

The steps above install the upstream release from the plugin catalog. To run this fork, use Traefik's local plugin mode:

1. Place the contents of this repository, including the `vendor` directory, under `plugins-local/src/github.com/NX211/traefik-proxmox-provider/` in Traefik's working directory. In the official container image that is `/plugins-local/src/github.com/NX211/traefik-proxmox-provider/`:

```yaml
services:
  traefik:
    image: traefik:3.8
    volumes:
      - ./local-plugins/:/plugins-local/:ro
```

2. Declare the plugin in Traefik's static configuration with `localPlugins` instead of `plugins`. A local plugin has no `version`:

```yaml
experimental:
  localPlugins:
    traefik-proxmox-provider:
      moduleName: github.com/NX211/traefik-proxmox-provider
```

3. Configure the provider under `providers.plugin.traefik-proxmox-provider`, also in the static configuration, as shown above or in [Multiple Proxmox Endpoints](#multiple-proxmox-endpoints).

Traefik loads the plugin source at startup. After replacing the files, restart Traefik.

### Traefik Version

Traefik v3.7.17 panics while loading this plugin (upstream issue [#58](https://github.com/NX211/traefik-proxmox-provider/issues/58)). The cause was in Traefik, which fixed it in v3.7.18 and v3.8.0 by moving to Yaegi v0.16.3 ([traefik/traefik#14197](https://github.com/traefik/traefik/issues/14197)). This branch is tested with Yaegi v0.16.3 and runs under Traefik v3.8.0; with Yaegi v0.16.1 the same test crashes. Use Traefik v3.7.18 or later. The branch has not been tested with older Traefik releases.

If the plugin fails to load, Traefik does not start. Before a Traefik upgrade, run the tests with the Yaegi version of the new Traefik release. The Makefile target `yaegi_test` covers the root package only; the following runs all three packages:

```bash
mkdir -p ./tmp/src/github.com/NX211/traefik-proxmox-provider
cp -r ./internal ./provider ./vendor ./*.go ./.traefik.yml ./go.mod ./go.sum ./tmp/src/github.com/NX211/traefik-proxmox-provider/
for pkg in "" /provider /internal; do
  GOPATH=$(pwd)/tmp GO111MODULE=off yaegi test "github.com/NX211/traefik-proxmox-provider$pkg"
done
rm -rf ./tmp
```

## Configuration

### Provider Options

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `pollInterval` | `string` | `"30s"` | How often to poll the Proxmox API for changes |
| `apiEndpoint` | `string` | - | The URL of your Proxmox VE API |
| `apiTokenId` | `string` | - | The API token ID (e.g., "root@pam!traefik_prod") |
| `apiToken` | `string` | - | The API token secret |
| `apiLogging` | `string` | `"info"` | Log level for API operations ("debug" or "info") |
| `apiValidateSSL` | `string` | `"true"` | Whether to validate SSL certificates |
| `nodes` | `list` | - | Multiple Proxmox endpoints (see [Multiple Proxmox Endpoints](#multiple-proxmox-endpoints)) |

### Multiple Proxmox Endpoints

If your VMs and containers are spread across separate, standalone Proxmox installations (not joined in a cluster), a single `apiEndpoint` can only see one of them. The `nodes` list lets one plugin instance poll several Proxmox APIs and merge everything it finds into a single dynamic configuration.

> **Note:** If your Proxmox nodes are part of the same cluster you don't need this — the plugin already discovers every node in a cluster through a single `apiEndpoint`.

Each entry accepts the same fields as the flat single-endpoint config, plus a `name`:

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `name` | `string` | `node-<index>` | Logical name for this endpoint, used in logs and to disambiguate auto-generated router/service IDs |
| `apiEndpoint` | `string` | - | The URL of this Proxmox VE API |
| `apiTokenId` | `string` | - | The API token ID for this endpoint |
| `apiToken` | `string` | - | The API token secret for this endpoint |
| `apiLogging` | `string` | `"info"` | Log level for this endpoint |
| `apiValidateSSL` | `string` | `"true"` | Whether to validate SSL certificates for this endpoint |

```yaml
providers:
  plugin:
    traefik-proxmox-provider:
      pollInterval: "30s"
      nodes:
        - name: "pve1"
          apiEndpoint: "https://pve1.example.com:8006"
          apiTokenId: "root@pam!traefik"
          apiToken: "your-token-1"
        - name: "pve2"
          apiEndpoint: "https://pve2.example.com:8006"
          apiTokenId: "root@pam!traefik"
          apiToken: "your-token-2"
```

A few things worth knowing about this mode:

- The flat single-endpoint config keeps working exactly as before. When `nodes` is present, the flat `apiEndpoint`/`apiTokenId`/`apiToken` fields are ignored.
- An endpoint that is down does not stop the provider from starting, and it never affects the routes discovered on the other endpoints. Unreachable endpoints are logged as warnings and retried on every poll.
- When a VM/container has `traefik.enable=true` but no explicit router/service names in its labels, the auto-generated fallback IDs are prefixed with the endpoint `name` (e.g. `pve1-myvm-100`) so identical VM names or IDs on different hosts can't collide. Explicit names from labels (e.g. `traefik.http.routers.myapp.rule=...`) are used as-is — keeping those unique across hosts is up to you.

### Logging

Traefik writes everything a plugin prints to standard output into its own log at level `DEBUG`, and everything printed to standard error at level `ERROR`. This branch sorts its messages accordingly:

| Message | Output | Level in the Traefik log |
|---------|--------|--------------------------|
| Warnings and errors, for example an unreachable endpoint or a guest for which no IP address was found | standard error | `ERROR` |
| `Connected to Proxmox VE version …`, on the first successful poll of each endpoint | standard error | `ERROR` |
| `Created router and service …`, `Created middleware …`, `Skipping service …`, on every poll | standard output | `DEBUG` |
| API requests, API responses and per-guest scan lines, only with `apiLogging: "debug"` | standard output | `DEBUG` |

Two consequences:

- The `Connected to Proxmox VE version …` line is logged at level `ERROR` although it reports success. It is kept on standard error so that it stays visible with Traefik's default log level.
- `apiLogging: "debug"` alone shows nothing. The additional messages go to standard output, so they appear only while Traefik's own `log.level` is `DEBUG`.

Upstream sends all messages through `log.Printf`, which ends up on standard error. There, every poll writes one `ERROR` line per guest into the Traefik log.

## Proxmox API Token Setup

The Traefik Proxmox Provider needs an API token with specific permissions to read VM and container information. Here's how to set up the proper token and permissions:

```bash
# Create a role for Traefik provider with minimum required permissions

## For Proxmox VE 8.x or earlier:
pveum role add traefik-provider -privs "VM.Audit,VM.Monitor,Sys.Audit,Datastore.Audit"

## For Proxmox VE 9.0 or later (VM.Monitor was removed and replaced with granular privileges):
pveum role add traefik-provider -privs "VM.Audit,VM.GuestAgent.Audit,Sys.Audit,Datastore.Audit"

# Create an API token for your user (replace with your actual username)
pveum user token add root@pam traefik_prod

# Assign the role to the token for all paths
pveum acl modify / -token 'root@pam!traefik_prod' -role traefik-provider
```

> **Note:** If you are upgrading from Proxmox VE 8.x to 9.x, you must update your API token role. The `VM.Monitor` privilege was removed in PVE 9.0 and replaced with `VM.GuestAgent.Audit` (required for reading VM network interfaces via the QEMU guest agent). Without this, the provider will receive 403 errors when discovering VM IP addresses.

Make sure to save the API token value when it's displayed, as it won't be shown again.

## Usage

1. Create an API token in Proxmox VE as described above

2. Configure the provider in your Traefik configuration:
   - Set the `apiEndpoint` to your Proxmox VE server URL
   - Set the `apiTokenId` and `apiToken` from step 1
   - Adjust other options as needed

3. **Very Important**: Add Traefik labels to your VMs/containers:
   - Edit your VM/container in Proxmox VE
   - Go to the "Summary" page and edit the "Notes" box by clicking the pencil icon
   - Add one Traefik label per line with the format `traefik.key=value`
   - **At minimum** add `traefik.enable=true` to enable Traefik for this VM/container

4. Restart Traefik to load the new configuration

## VM/Container Labeling

The provider looks for Traefik labels in the VM/container notes field. Each line in the Notes field starting with `traefik.` will be treated as a Traefik label.

### Required Labels

- `traefik.enable=true` - Without this label, the VM/container will be ignored. The value is parsed with Go's `strconv.ParseBool`, as in Traefik's own providers: `true`, `True`, `TRUE`, `t`, `T` and `1` enable the guest. `yes` and `on` do not.

### Common Labels

- `traefik.http.routers.<name>.rule=Host(`myapp.example.com`)` - The router rule for this service
- `traefik.http.services.<name>.loadbalancer.server.port=8080` - The port to route traffic to (defaults to 80)

### Advanced Label Examples

#### Named Routers and Services

```
traefik.enable=true
traefik.http.routers.myapp.rule=Host(`myapp.example.com`)
traefik.http.services.appservice.loadbalancer.server.port=8080
traefik.http.routers.myapp.service=appservice
```

#### EntryPoints

```
traefik.http.routers.myapp.entrypoints=websecure
```

#### Middlewares

A router can reference middlewares from any provider:

```
traefik.http.routers.myapp.middlewares=compression,auth@file
```

Middlewares can also be defined on the VM/container itself:

```
traefik.http.middlewares.<name>.<type>.<field>=<value>
```

The provider creates one middleware per `<name>`. A router of the same provider references it by that name, without a provider suffix. This example sends requests for `/` to `/admin/` and leaves all other paths alone:

```
traefik.enable=true
traefik.http.services.myapp.loadbalancer.server.port=80
traefik.http.routers.myapp.rule=Host(`myapp.example.com`)
traefik.http.routers.myapp.service=myapp
traefik.http.routers.myapp-root.rule=Host(`myapp.example.com`) && Path(`/`)
traefik.http.routers.myapp-root.service=myapp
traefik.http.routers.myapp-root.middlewares=myapp-root-rewrite
traefik.http.middlewares.myapp-root-rewrite.replacePath.path=/admin/
```

Supported types: `addPrefix`, `stripPrefix`, `stripPrefixRegex`, `replacePath`, `replacePathRegex`, `redirectRegex`, `redirectScheme`, `chain`, `basicAuth`, `digestAuth`, `forwardAuth`, `headers`, `ipAllowList`, `ipWhiteList`, `rateLimit`, `inFlightReq`, `buffering`, `circuitBreaker`, `compress`, `contentType`, `errors`, `passTLSClientCert` and `retry`. The fields follow the [Traefik middleware reference](https://doc.traefik.io/traefik/middlewares/http/overview/).

Notes:

- Label keys are converted to lower case, so the names of routers, services and middlewares end up in lower case. Use lower-case names when a router references a middleware defined in labels.
- Each middleware name takes one type.
- Middleware names are not prefixed with the endpoint name. With [multiple endpoints](#multiple-proxmox-endpoints), keep them unique across hosts.
- A middleware that cannot be built is reported in the log and left out.

#### Router Priority

The provider does not set a priority unless a label asks for one. Traefik then orders routers by the length of their rule, so the more specific of two overlapping rules wins. In the example above, `myapp-root` (`Host && Path`) takes precedence over `myapp` (`Host`) for the path `/`.

To set a priority explicitly:

```
traefik.http.routers.myapp.priority=100
```

Upstream assigns priority 1 to every router without such a label. Overlapping routers then tie, and which one answers can change from one Traefik start to the next.

#### TLS Configuration

```
traefik.http.routers.myapp.tls=true
traefik.http.routers.myapp.tls.certresolver=myresolver
traefik.http.routers.myapp.tls.domains=example.com
traefik.http.routers.myapp.tls.options=tlsoptions@file
```

#### Health Checks

```
traefik.http.services.myservice.loadbalancer.healthcheck.path=/health
traefik.http.services.myservice.loadbalancer.healthcheck.interval=10s
traefik.http.services.myservice.loadbalancer.healthcheck.timeout=5s
traefik.http.services.myservice.loadbalancer.healthcheck.scheme=http
traefik.http.services.myservice.loadbalancer.healthcheck.port=8088
traefik.http.services.myservice.loadbalancer.healthcheck.followRedirects=true
traefik.http.services.myservice.loadbalancer.healthcheck.method=GET

```

#### Sticky Sessions

```
traefik.http.services.myservice.loadbalancer.sticky.cookie.name=session
traefik.http.services.myservice.loadbalancer.sticky.cookie.secure=true
traefik.http.services.myservice.loadbalancer.sticky.cookie.httponly=true
```

#### HTTPS Backend Services

```
traefik.http.services.myservice.loadbalancer.server.scheme=https
```

### Full Example of VM/Container Notes

```
My application server
Some notes about this server

traefik.enable=true
traefik.http.routers.myapp.rule=Host(`myapp.example.com`)
traefik.http.routers.myapp.entrypoints=websecure
traefik.http.routers.myapp.middlewares=auth@file,compression
traefik.http.routers.myapp.tls=true
traefik.http.routers.myapp.tls.certresolver=myresolver
traefik.http.services.myapp.loadbalancer.server.port=8080
traefik.http.services.myapp.loadbalancer.healthcheck.path=/health
```

## How It Works

1. The provider connects to your Proxmox VE cluster via API
2. It discovers all running VMs and containers on all nodes
3. For each VM/container, it reads the notes field looking for Traefik labels
4. If `traefik.enable=true` is found, it creates a Traefik router and service. Names are processed in sorted order; a router without a `service` label and without a service of the same name uses the first service name in that order
5. The provider attempts to get IP addresses for the VM/container 
6. If IPs are found, they're used as server URLs; otherwise, the VM/container hostname is used
7. This process repeats according to the configured poll interval

## Examples

### Basic Configuration

```yaml
providers:
  plugin:
    traefik-proxmox-provider:
      pollInterval: "30s"
      apiEndpoint: "https://proxmox.example.com"
      apiTokenId: "root@pam!traefik_prod"
      apiToken: "your-api-token"
      apiLogging: "debug"  # Use debug for troubleshooting
      apiValidateSSL: "true"
```

### VM/Container Label Examples

Simple web server:
```
traefik.enable=true
traefik.http.routers.app.rule=Host(`myapp.example.com`)
```

Secure website with HTTPS:
```
traefik.enable=true
traefik.http.routers.secure.rule=Host(`secure.example.com`)
traefik.http.routers.secure.entrypoints=websecure
traefik.http.routers.secure.tls=true
traefik.http.routers.secure.tls.certresolver=dnschallenge
```

API with authentication and rate limiting:
```
traefik.enable=true
traefik.http.routers.api.rule=Host(`api.example.com`)
traefik.http.routers.api.middlewares=auth@file,ratelimit@file
traefik.http.services.api.loadbalancer.server.port=3000
```

Multiple hosts with path-based routing:
```
traefik.enable=true
traefik.http.routers.multi.rule=Host(`example.com`,`www.example.com`) && PathPrefix(`/api`)
traefik.http.routers.multi.priority=100
```

## Troubleshooting

If your services aren't being discovered:

1. **Enable debug logging**: Set `apiLogging: "debug"` and Traefik's own `log.level` to `DEBUG`, then check Traefik's log file. Both are needed, see [Logging](#logging)
2. **Verify VM/container config**: Must have `traefik.enable=true` in notes and be in "running" state
3. **Test API access** from the Traefik host:
   ```bash
   curl -k -H "Authorization: PVEAPIToken=root@pam!traefik_prod=YOUR-TOKEN" \
     https://proxmox:8006/api2/json/nodes
   ```
4. **Check token permissions**: Verify in Proxmox UI under **Datacenter → Permissions → API Tokens**
5. **Provider config location**: The plugin config belongs in Traefik's **static** config (`traefik.yaml`), not dynamic config

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
