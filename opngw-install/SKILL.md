---
name: opngw-install
description: "Install and run opngw: the single-host installer with hosting, object storage and databases, the standalone gateway for development, Docker Compose, the cluster, runner, storage and database nodes, and the opngw command line tool. Use when opngw, opngw-gateway or an opngw image is missing, or when setting up an installation."
license: AGPL-3.0-only (text), MIT (code examples and starters)
metadata:
  version: "0.1.14"
---

# Install opngw

There are no published images or packages yet; build from source. Pick the smallest setup that does
the job.

| Goal | Setup |
|---|---|
| Develop an application | Standalone gateway (`opngw-app` prepares it) |
| Console, deployments, API keys, several tenants | Compose, one host |
| High availability | Compose cluster, or packages with systemd |

## Command line tool

Released on its own ([opngw-cli](https://github.com/benouarets-dev/opngw-cli)). Every
installation serves the install script at `/cli/install` of its tenant console, with that console
filled in; it also links `docker-credential-opngw` (for `opngw registry setup`):

```sh
curl -fsSL https://<console>/cli/install | sh   # macOS, Linux; checks the SHA-256
opngw --version
opngw login                                     # the console the script stored
opngw app connect                               # QR code: connect the opngw app (--authenticator)
```

Without an installation at hand:
`curl -fsSL https://raw.githubusercontent.com/benouarets-dev/opngw-cli/main/install.sh | sh`, then
`opngw login --server https://<console>`. The script stores the console in `config.json` only when
there is none yet. It installs to `/usr/local/bin` if writable, else `~/.local/bin`;
`OPNGW_INSTALL_DIR`, `OPNGW_VERSION` and `OPNGW_SERVER` override. Windows: the `.zip` of the release (PowerShell steps in the opngw-cli
README). From source: `cargo install --locked --git https://github.com/benouarets-dev/opngw-cli`.

## Gateway

Needs Rust 1.100 or newer.

```sh
cargo install --locked --git https://github.com/benouarets-dev/opngw opngw-gateway
opngw-gateway --version
```

From a checkout: `cargo build --release -p opngw-gateway`. Runner, storage and database nodes also
need the host agent (opngw-agent).

## Images

```sh
git clone https://github.com/benouarets-dev/opngw && cd opngw
for target in control gateway edge agent; do
  docker build -f deploy/docker/Dockerfile --target $target -t opngw/$target:dev .
done
for app in console platform login; do
  docker build -f deploy/docker/console.Dockerfile --build-arg APP=$app -t opngw/$app:dev .
done
```

Builders with little memory: `--build-arg CARGO_PROFILE_RELEASE_LTO=off --build-arg CARGO_BUILD_JOBS=2`.

## One server for production

`curl -fsSL https://raw.githubusercontent.com/benouarets-dev/opngw/main/install.sh | bash -s -- --domain
example.com --acme-email ops@example.com` (or `./install.sh …` in a checkout; Ubuntu/Debian, Docker;
pulls the latest release's images from `ghcr.io/benouarets-dev/opngw`, `--build` builds them from
source; later `… | bash -s -- --update` updates to the newest release of the channel and keeps
every setting: `--channel final|beta|dev` (kept; `beta` adds prereleases `vX.Y.Z-beta.N`, `dev`
also dev builds `vX.Y.Z-dev.N` of a private feed), `--auto-updates on|off` and
`--auto-update-interval <secs>` (kept; automatic updates with health gate and rollback),
`--version v0.1.11` for exactly one release) runs the
control plane, consoles, sign-in pages and a gateway on one host. The gateway owns 80/443 and
serves the tenant console on `app.<domain>` and the platform console on `admin.<domain>` itself (`[[platform_route]]` in `control.toml`,
certificates from opngw's ACME client); there is no Caddy or HAProxy. Opt a console out with
`--no-console-letsencrypt` / `--no-platform-letsencrypt` to keep it on a local address
(`--console-bind`, `--platform-bind`). The same host runs the runner
for hosted applications (joins by itself), an internal registry (`127.0.0.1:5000`, TLS + login)
and rootless BuildKit (mTLS); see docs/adr/0057-single-host-hosting-stack.md. A storage node
(object storage, docs/guides/storage.md) and a database node (SQLite, docs/guides/databases.md)
serve applications only through bindings: the `bindings` service (agent image, container
opngw-bindings) is attached to every application network and reaches the gateway's bindings
listener (`gateway:7443`, mutual TLS) — ADR-0083. `--public-storage` / `--public-database`
publish them as well on `s3.<domain>` / `db.<domain>` (`--storage-domain`, `--database-domain`)
for tools outside the installation; `--update` drops them unless given again.
`--public-storage` also writes `[hosting] storage_endpoint = "https://<storage domain>"`, the S3
endpoint a bucket's Iceberg catalog hands to external clients (PyIceberg, DuckDB, Spark); without
it loading a table answers 422 (the internal `http://storage:9000` is never vended).
`--public-bucket-domain <fqdn>` adds managed public URLs of buckets (`https://<bucket id>.<fqdn>`,
wildcard DNS `*.<fqdn>`; `[hosting.public_buckets] domain`, ADR-0127); custom domains of buckets
work without it (`[hosting.public_buckets] upstream = ["storage:9000"]`). The
`--stream-host <fqdn>` writes `[hosting.stream]` for Stream (ADR-0131; kept in `.env` as
`STREAM_HOST`): `host`, `listen = "0.0.0.0:8448"` with `upstream = ["control:8448"]` (the
management API is loopback-only, so the Stream host has its own listener), `transcoder_image =
<registry>/opngw-transcoder:<tag>` and, with a private ACME root, `job_ca` (passed to the
transcoders as `OPNGW_JOB_CA`); the host needs DNS to the gateway.
`--apple-app-ids <team id>.<bundle id>[,…]` (kept in `.env` as `APPLE_APP_IDS`) is passed to the
tenant console as `OPNGW_APPLE_APP_IDS`: it serves `/.well-known/apple-app-site-association` for the
opngw iOS app (Universal Links); without it that path answers 404. The
control plane serves the organizations' image registry on `registry.<domain>` (`--registry-domain`;
`[registry]`, forwards to the internal registry; docs/guides/registry.md).

Without `--non-interactive` it asks for missing values; `--install-docker` installs Docker Engine,
`--region` labels the gateway (`eu`), `--sync-host` is the name other nodes reach the control plane
by, `--acme-staging` tests against Let's Encrypt staging, `--configure-only` writes configuration,
keys and the host firewall but neither pulls, builds nor starts (images loaded otherwise, e.g. by
the opngw repository's `e2e-devhost.sh`, the end-to-end check of bindings and scale to zero on a
disposable Docker host; `E2E_HOST=<ssh host>`, cleans up after itself). The runner pulls only from
`--allow-registries` (default `localhost:5000,docker.io/library`, comma separated); add e.g.
`ghcr.io/acme` for prebuilt images; `<registry>/postgres` (opngw's PostgreSQL images of the
release) is always added by docker-compose.yml. It pins PostgreSQL 16, 17 and 18 by digest
(`[hosting] postgres_images`); a version it cannot pull is not offered. It also pins the
release's `workerd` image for isolate hosts (`OPNGW_WORKERD_IMAGE` in `.env`, built from the
agent's repository with `--build`; ADR-0086); without it isolate components do not run.
`OPNGW_ISOLATE_HOST_IDLE` in `.env` (default `30m`, `0` = at once) is how long a tenant's isolate
host stays warm after all its isolates went to sleep; meanwhile they wake in milliseconds.
An isolate host's memory limit is 64 MiB plus the `resources.memory` budgets of its isolates
(default 128 MiB each). A host that stopped while serving (killed for its memory, or after it
stopped answering) starts again in place within seconds; the runner's report names an
out-of-memory kill and logs `isolate_host_oom`. `OPNGW_STATE_VOLUME` (`opngw_runner-data`, the
volume of the runner's state directory) lets hosts mount their prepared files read-only instead
of copying them (ADR-0086 addendum 2026-12-08).
`OPNGW_CLASS_HOST_IDLE` (default `30m`, at least 10 s) is how long a Durable Object class host of a
container component keeps running while its environment sleeps (it starts again for an event or
15 s before an alarm; agent 0.1.6, ADR-0121 §2).
Durable Objects (ADR-0091) live in the runner's volume `opngw_objects` (`OPNGW_OBJECTS_VOLUME`,
mounted at `/var/lib/opngw-objects`): one SQLite file per object under
`<tenant>/<application>/<environment>/`; an environment with Durable Objects stays on that
runner. The runner backs changed objects up online into the runners' backup bucket (ADR-0092;
needs `[hosting] backup_endpoint`) every `[hosting] objects_backup_minutes` (default 15, `0` =
on request only), kept seven days; when a runner is lost, remove its node and restore the
environment onto another runner (`POST …/environments/{environment}/objects/restore`). The runner
makes each namespace directory itself, mode `0577` (workerd writes, the runner only reads while
the host runs); a restore moves replaced namespaces to `.opngw-replaced.<namespace>` next to them.
`.opngw-stale-*` directories (owned by 65534, from agents before 0.1.6) are old replaced data the
runner cannot delete: remove them as root when no longer needed.

Mail (ADR-0157): `--mail-hostname mx1.example.com` writes `[smtp]` into `gateway.toml` (listener
on 2525, Docker publishes host port 25 via `SMTP_BIND`) and `[email]` + `[email.routing] mx` into
`control.toml`; `--email-relay host:port` (`--email-relay-tls starttls|tls|none`) sends through a
relay instead of direct delivery; `--email-spf` sets the return-path SPF mechanisms (default
`a:<mail hostname>`); `--smtp-bind` overrides the host bind. `[smtp] dnsbl = [...]` adds DNS
blocklists (none by default). Needs from the operator: port 25 open inbound, A record and MX
records for receiving; PTR-matched egress IPs and outbound port 25 for direct delivery. Lab check:
`E2E_HOST=opngw-dev scripts/e2e-devhost.sh … mail` (Mailpit relay, dnsmasq lab zone).

Hosted applications and builds are tenant code. `install.sh` installs `opngw-firewall.service`
(`deploy/host/opngw-firewall.sh`, needs iptables and systemd, else it warns): application networks
come from `OPNGW_TENANT_SUBNETS` (`10.234.0.0/16`) and reach the internet and public addresses,
not other tenants, the platform's services, the host or private ranges; BuildKit sits in its own
network opngw-build (docs/adr/0072-tenant-network-isolation.md). Containers without `resources`
get 1 GiB of memory and one CPU core. `[hosting] storage_quota_bytes` in `control.toml` limits the
bytes each tenant keeps in buckets (commented out: no limit).

The stack includes an `updater` container: platform administrators update from the platform
console (no downgrades), which runs `install.sh --update --version …` through the host's Docker
Engine and shows the installer's log (`[updates]` in `control.toml`, `/api/v1/platform/updates`;
docs/adr/0079-in-dashboard-updates.md). Every update copies the control database first and passes a
health gate (control `/readyz`, gateway `/readyz`, consoles and registry through the gateway); on
failure the updater restores the copy, reinstalls the previous version and marks the release bad
(`rolled_back`). Automatic updates (off by default; `[updates] auto`, or
`PUT /api/v1/platform/updates/auto`) install the newest good release of the channel on their own. It leaves the host firewall and
AppArmor profile as they are; run `./install.sh --update` on the host when a release changes them.

## One host with Docker Compose

```sh
cd deploy/compose/single
export OPNGW_SETUP_KEY=$(openssl rand -hex 32)
docker compose up -d
docker compose logs control | grep setup_token
# logged once, valid across restarts until the first admin; a fresh one (the old one stops working):
docker compose exec control opngw-control setup-token --rotate
```

| Address | What |
|---|---|
| `http://localhost:3001` | Platform console: first admin (one-time setup token), organizations, nodes |
| `http://localhost:3000` | Tenant console |
| `https://localhost:8443` | Gateway (self-signed until a certificate is issued) |

First steps, by a person in the browser because passkeys are required:

1. Platform console: enter the setup token, register a passkey, save the recovery codes.
2. Create an organization and a tenant.
3. Tenant console → Settings → API tokens: a token for `opngw` (`opngw-config`).

Keep `OPNGW_SETUP_KEY`: it registers gateways. The volumes hold the PKI master key and the snapshot
signing key; back them up.

## Cluster

`deploy/compose/cluster` starts a control plane, gateways in two regions and edges;
`deploy/compose/cluster/smoke.sh` starts it, scales it and checks that every edge forwards. Nodes on
other hosts join with a setup key from the platform console → Nodes → Setup keys:

```toml
# gateway.toml
[listener]
address = "0.0.0.0:8443"
http_address = "0.0.0.0:80"

[admin]
address = "127.0.0.1:9090"

[sync]
endpoint = "https://control.example.com:8444"
ca = "/etc/opngw/sync-ca.pem"
setup_key_file = "/run/secrets/opngw-setup-key"
node_name = "gw-eu-1"
state_dir = "/var/lib/opngw"
```

Check a file before starting a node: `opngw-gateway --check --config gateway.toml`.

Runners for hosted applications (M18) join with a setup key of the role **Runner** and run the
Docker Engine plus the host agent `opngw-agent run` (guide: docs/guides/runners.md). Install the
host firewall there too (`deploy/host/opngw-firewall.sh`, `deploy/systemd/opngw-firewall.service`),
with the same pool as `--tenant-subnets` (default `10.234.0.0/16`):

```sh
opngw-agent enroll --endpoint https://control.example.com:8444 --ca /etc/opngw/sync-ca.pem \
  --setup-key-file /run/secrets/opngw-setup-key --state-dir /var/lib/opngw-agent
opngw-agent run --endpoint https://control.example.com:8444 --ca /etc/opngw/sync-ca.pem \
  --publish-address 127.0.0.1 --allow-registry ghcr.io/acme
```

`--publish-address` must be a private address (never `0.0.0.0`); without `--allow-registry` every
image is refused. Builds need `--buildkit-addr`; private registries `--registry-auth`.

gVisor (ADR-0169): `./install.sh --sandbox gvisor` installs the gVisor release pinned in
`install.sh` (SHA-256 checked) as the Docker Engine runtime `runsc`. The runner (`OPNGW_SANDBOX=gvisor`)
probes it at start and every 6 h by running its own image under `runsc`, and it is verified only
while the probe passes. Components with `isolation: sandboxed` go only to verified runners and
never run on `runc`. `--sandbox-policy available|required|preferred` sets `[hosting] sandbox`;
both settings are kept. Without a verified runner the deployment answers `sandbox_unavailable` (422
`runtime_incompatible`) or `no_sandboxed_runner` (409). Isolate components cannot be sandboxed
(`sandbox_unsupported`). Maintainers pin a new release with `./scripts/gvisor-bump.sh <release>` in the opngw repository.

Builder nodes (M18, ADR-0167) take image builds off the runners: a setup key of the role
**Builder**, then on the builder host `./install.sh --role builder --join https://control.example.com:8444
--join-ca sync-ca.pem --setup-key-file <file> [--node-name builder-1] [--registry-auth <file>]
[--registry-ca <file>]` (rootless BuildKit plus `opngw-agent build` as compose project
`opngw-builder`). A builder receives build jobs only (no workloads, secrets, configuration or node
certificate). Builds go to the online builder with the fewest builds, else to the deployment's
runner; a builder silent for two minutes loses its unfinished builds; each build stops after 55
minutes. The login of an external registry lives on tmpfs for one build only
(`--build-secrets-dir`) and is never in arguments or logs.

Storage nodes for object storage (M19) join with a setup key of the role **Storage** and run
`opngw-agent storage` (guide: docs/guides/storage.md); the S3 API listens on a private address:

```sh
OPNGW_SETUP_KEY_FILE=/run/secrets/opngw-setup-key opngw-agent storage \
  --endpoint https://control.example.com:8444 --ca /etc/opngw/sync-ca.pem \
  --state-dir /var/lib/opngw-storage --listen 10.0.0.7:9000 \
  --advertise-url http://10.0.0.7:9000 --replication-listen 10.0.0.7:9001
```

Several storage nodes replicate each bucket (ADR-0139): every node needs `--advertise-url` (the S3
URL the other nodes forward to; without it the node keeps its data alone, so never put two such
nodes behind one endpoint) and reaches the others on the replication port (default listen address
with port 9001, signed calls, keep it private). The `s3.` platform route lists every storage node as
upstream. `[storage]` in `control.toml`: `replication_factor` (default 3), `failover_after_secs`
(30), `replace_after_secs` (900). Writes are acknowledged by a majority of a bucket's replicas;
reads see every acknowledged write on any node.

Database nodes for SQLite (M19) join with a setup key of the role **Database** and run
`opngw-agent database` with the same options (state `/var/lib/opngw-database`, default listen
`127.0.0.1:9100`; guide: docs/guides/databases.md).

## Standalone gateway

Pools, routes and API keys in the file, no control plane. Not combined with `[sync]`.

```toml
# gateway.toml
[listener]
address = "0.0.0.0:8443"
tls = { cert = "certs/gateway.pem", key = "certs/gateway-key.pem" }

[admin]
address = "127.0.0.1:9090"

[[pool]]
name = "app"
targets = ["127.0.0.1:8000"]
health_check = { path = "/healthz" }

[[route]]
prefix = "/api"
pool = "app"
access = { api_key = { scopes = ["items:read"] }, oauth = { directory = "corp", scopes = ["items.read"] } }
rate_limits = [{ key = "credential", requests = 100, window_seconds = 60 }]

[[api_key]]
id = "k1a2b3c4d5"
sha256 = "4a44dc15364204a80fe80e9039455cc1608281820fe2b24f1e5233ade6af1dd5"
scopes = ["items:read"]

[[directory]]
name = "corp"
issuer = "https://login.example.com/"
jwks_uri = "https://login.example.com/.well-known/jwks.json"
audiences = ["api://example"]
```

The key a client sends is `opngw_live_<id>_<secret>`; `sha256` is the SHA-256 of `<secret>` in hex.
Every option with its default: `deploy/config/gateway.example.toml` and
`deploy/config/control.example.toml` in the repository; `[hosting]` is shown below.

## Sign-in pages of user directories

Needed only for applications that sign people in with opngw (`opngw-auth`): the app `login/` (port 3002,
`OPNGW_LOGIN_API_URL`) behind the gateways, and `[login]` and, for invitations, sign-up and
password reset, `[mail]` in `control.toml` (next section).

Development without domain and mail server: `deploy/compose/single/compose.dev.yaml` (directory on the domain
`localhost:3002`, mails in Mailpit at `http://localhost:8025`).

## Control plane settings worth knowing

```toml
# control.toml
public_origin = "https://console.example.com"
signing_key = "/var/lib/opngw/sync-signing.pk8"

[listener]
address = "127.0.0.1:8080"

[database]
url = "sqlite:///var/lib/opngw/control.db"   # or postgres://…; PostgreSQL 14+ (ADR-0150)

[pki]
master_key = "/var/lib/opngw/pki-master.key"
public_url = "https://control.example.com"
auto_setup = true

[sync]
address = "0.0.0.0:8444"
names = ["control.example.com"]
ca_out = "/shared/sync-ca.pem"

[acme]
directory = "https://acme-v02.api.letsencrypt.org/directory"
contact = ["mailto:ops@example.com"]
accept_terms = true

[login]
address = "127.0.0.1:8082"       # for the sign-in pages only
upstream = ["127.0.0.1:3002"]    # sign-in pages as gateways reach them

[mail]                           # invitations, sign-up, password reset
host = "smtp.example.com"
port = 587
security = "starttls"
from = "no-reply@example.com"
username = "opngw"
password_file = "/run/secrets/smtp-password"

[hosting]                        # hosted applications (install.sh writes it)
build_registry = "registry:5000"           # BuildKit pushes here
pull_registry = "localhost:5000"           # runners pull from here
backup_endpoint = "http://storage:9000"    # database backups; none without it
storage_quota_bytes = 107374182400         # per tenant in buckets; no limit without it
postgres_images = { "18" = "docker.io/library/postgres:18-alpine@sha256:0000000000000000000000000000000000000000000000000000000000000000" }
[hosting.bindings]                # data services only inside the installation (ADR-0083)
address = "gateway:7443"         # the gateways' bindings listener ([listener] bindings_address)
storage = "storage:9000"         # S3 API of the storage node, as the gateways reach it
database = "database:9100"       # SQLite query API of the database node
control = "control:8447"         # the control plane's bindings API as the gateways reach it (workflow bindings, ADR-0091)
control_listen = "0.0.0.0:8447"  # where the control plane serves it (inside the installation, never published)
[hosting.public_buckets]          # public buckets through the gateways (ADR-0127)
upstream = ["storage:9000"]      # default: bindings.storage
domain = "pub.example.com"       # managed URLs <bucket id>.pub.example.com; none without it
rate_limit_per_minute = 1200     # per client address on managed URLs
[hosting.internal_dns]            # runners' internal DNS (ADR-0118), on by default
upstreams = ["10.0.0.10"]        # ip or ip:port, at most 4; default Cloudflare; ["system"]: host's
service_addresses = ["10.0.0.2"] # smtp.opngw (where containers reach the control plane)
ttl_seconds = 60                 # services and node names; components always 5 s

[[platform_route]]               # the gateway serves the consoles itself (no other proxy)
host = "app.example.com"
upstream = ["control:3000"]

[[platform_route]]
host = "admin.example.com"
upstream = ["control:3001"]

[[platform_route]]               # object storage; may exceed the gateways' body limit
host = "s3.example.com"
upstream = ["storage:9000"]
max_body_bytes = 5905580032
timeout_ms = 300000

[[platform_route]]               # SQLite query API
host = "db.example.com"
upstream = ["database:9100"]
timeout_ms = 60000

[registry]                       # organizations' image registry (needs its own listener for /v2/)
address = "0.0.0.0:5080"
public_host = "registry.example.com"
upstream = "https://registry:5000"            # the internal registry
upstream_ca = "/etc/opngw/registry-ca.crt"
upstream_password_env = "OPNGW_REGISTRY_PASSWORD"

[[platform_route]]               # registry: large layers, long uploads
host = "registry.example.com"
upstream = ["control:5080"]
max_body_bytes = 10737418240
timeout_ms = 300000

[push]                           # content-free app notifications (ADR-0163)
provider = "relay"               # relay (default, https://apn.opngw.com) | apns | none
# [push.apns]                    # direct APNs: install.sh --push-provider apns --apns-key-file …
# key_file = "/var/lib/opngw/apns/AuthKey.p8"   # path only; never read, copy or log the key
# key_id = "ABCDE12345"
# team_id = "FGHIJ67890"
# topics = ["com.opngw.app", "com.opngw.authenticator"]

[mfa]                            # sign-in approval in the opngw app (ADR-0163 §5)
required_for_admins = true       # platform admins, org owners/admins must connect an app

[updates]                        # updates from the platform console through the updater container
dir = "/var/lib/opngw/updates"   # volume shared with the updater (install.sh writes it)
channel = "final"                # final | beta | dev, until chosen in the platform console
auto = false                     # automatic updates (health gate + rollback), until switched there
auto_interval_secs = 900         # how often automatic updates look for a release

[domains]                        # lab/private installations only (ADR-0115 §5; empty by default)
trusted_suffixes = ["lab.example.com"]  # domains at/below count as verified without a TXT record
```

- `install.sh --postgres` (bundled postgres:17, password in `.env`) or `--database-url postgres://…`
  puts the control plane database on PostgreSQL; `--control-replicas N` (N > 1 needs one of them)
  adds `control-2 … control-N` in `.opngw/compose.control.yml` (alias `control`, no host ports,
  healthcheck `opngw-control ready`); one instance holds the jobs lease (ADR-0151). Existing
  SQLite data: stop, `opngw-control --migrate-to postgres://…`, then rerun install.sh.
- Internal DNS (ADR-0118 addendum 2026-12-06) is every runner workload's resolver: app/database/
  storage containers, class hosts and container instances at their network's `.254` (tenant view);
  isolate hosts and container jobs at the bridge address :53 (`dns` publishes its shared listener
  there, `OPNGW_DNS_SHARED_ADDRESS` on the runner); build steps via `[dns]` in `buildkitd.toml`
  (build network `.254`; a changed `buildkitd.toml` restarts BuildKit once idle via
  `deploy/updater/buildkit-reload.sh`); browsers via the egress proxy (shared address :53). Upstreams default to Cloudflare
  (1.1.1.1, 1.0.0.1, 2606:4700:4700::1111/::1001), UDP then TCP. `install.sh --dns-upstreams
  10.0.0.10` (or `system`) and `--no-internal-dns` are kept in `.env` (`DNS_UPSTREAMS`,
  `INTERNAL_DNS`). Verify from a workload's netns: `nsenter -t <pid> -n dig @127.0.0.11 <name>`.
- `install.sh --trusted-domains lab.example.com,…` writes `[domains]` and keeps it in `.env`
  (`TRUSTED_DOMAINS`). Never list a suffix tenants can register names under.

- `public_origin` must be the address people type: passkeys and the CSRF check depend on it.
- The mobile app signs in through the tenant console (`/app/authorize`, PKCE) and reaches the
  management API through the console's address. The apps read `/.well-known/opngw-configuration`
  and connect by QR code (Settings → Sign-in & security → Mobile apps, or `opngw app connect`).
  `[push] provider = "none"` sends no pushes; the apps still fetch their notifications. Accounts
  with a connected app approve console sign-ins by number matching; recovery codes bypass it
  (audited `mfa.bypass`). `[mfa] required_for_admins = false` for labs
  (`install.sh --mfa-required-for-admins false`, kept on `--update`). A lost phone without
  recovery codes: another platform admin removes it on the Privacy page, or on the host
  `docker compose exec control opngw-control mfa reset <email>` (audited `mfa.reset`).
  On iPhone a pending request is also a Live Activity (needs `[push]`, ends once none is open).
  On a phone browser the approval page offers a same-device link (`opngw://approve`,
  `opngw-auth://approve`): one-time, two minutes, Face ID in the app, only from the browser's
  sign-in address (else the app picks the number); opens the app used last (`apps` of
  `GET /auth/mfa`, else `opngw://`); audit `mfa.approve` names `method`.
- The management API is served in plain HTTP on loopback only; any other address needs `tls`.
- Probes: `/healthz`, `/readyz` and `/metrics` on the gateway's admin address. Keep it internal.
- Control plane database (ADR-0150): `[database] url` is SQLite (default, exactly one
  `opngw-control`) or `postgres://…` (PostgreSQL 14+, `max_connections` optional, password also from
  `OPNGW_DATABASE_PASSWORD`). Both engines run the same schema; backups with `--backup` are
  SQLite-only, use `pg_dump` for PostgreSQL (opngw-docs self-hosting/control-plane-database.md).

## Verify

```sh
curl -sf http://127.0.0.1:9090/readyz
curl -s --cacert ca.pem https://localhost:8443/.well-known/opngw/jwks.json
```

The JWKS lists one key per gateway. An unknown path answers `404` with `no_route`.
