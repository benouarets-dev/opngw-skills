---
name: opngw-app
description: "Build a new application or API behind the opngw gateway and host it on opngw, from an empty folder to a protected, deployed endpoint. Use when starting a service behind opngw, choosing a starter (Node.js, Python, Go), local development with a gateway, or writing the opngw.yaml application manifest with buckets, SQLite, PostgreSQL or external databases."
license: AGPL-3.0-only (text), MIT (code examples and starters)
metadata:
  version: "0.1.14"
---

# Build an application behind opngw

An application behind opngw does not handle passwords, API keys or tokens. The gateway
authenticates the caller, removes the credential and sends a signed `X-Opngw-Identity` header. The
application verifies that header and decides what the caller may do.

```text
client ──HTTPS + API key or token──▶ gateway ──signed identity──▶ your application
```

## Contract of every application

1. `GET /healthz` answers `200` without authentication. The gateway's health check calls it; expose
   no data there.
2. Every other endpoint verifies `X-Opngw-Identity` and answers `401` without a valid one. Never
   trust the header unverified, and never skip the check because "only the gateway can reach us".
3. Permissions come from the verified `scopes`. A missing scope is `403`.
4. The application listens on a private address. The gateway is the only way in from outside.
5. Configuration comes from the environment; a missing value stops the start (fail closed):

| Variable | Meaning |
|---|---|
| `OPNGW_JWKS_URL` | `https://<gateway>/.well-known/opngw/jwks.json` |
| `OPNGW_POOL_ID` | Expected audience: the **pool id** with a control plane, the **pool name** with a standalone gateway |
| `OPNGW_CA_FILE` | Optional PEM file, if the gateway's certificate comes from a private CA |
| `HOST`, `PORT` | Listen address, default `127.0.0.1:8000` |

## Steps

1. **Check the prerequisites:** `sh scripts/doctor.sh` (path relative to this skill). It only reads.
   Install what it reports missing (`opngw-install`).
2. **Copy a starter** into the project. All three implement the same endpoints and pass the same
   smoke test:

   | Starter | Verifies with | Start |
   |---|---|---|
   | `assets/node` | `jose` | `pnpm install && node server.mjs` |
   | `assets/python` | FastAPI + `PyJWT` | `uv run server.py` |
   | `assets/go` | standard library only | `go run .` |

   For another language follow `opngw-identity`. In an existing service add only the verifier and the
   `/healthz` endpoint.
   The starters are MIT-licensed: the application keeps its own license. Keep the SPDX lines in the
   files taken over.
3. **Start a local gateway:** copy `assets/local/` to `opngw-local/` in the project and run

   ```sh
   sh opngw-local/setup.sh          # certificates, API key and gateway.toml in .opngw/
   opngw-gateway --config .opngw/gateway.toml --pretty
   ```

   With Docker instead of a local binary:

   ```sh
   sh opngw-local/setup.sh docker
   OPNGW_UID=$(id -u) OPNGW_GID=$(id -g) docker compose -f opngw-local/compose.yaml up
   ```

   The container reaches the application on the host, so start it with `HOST=0.0.0.0`.
   `.opngw/` holds secrets and is git-ignored by its own `.gitignore`.
4. **Start the application** with the environment `setup.sh` prints, then check it:

   ```sh
   curl --cacert .opngw/ca.pem -H "X-Api-Key: $(cat .opngw/api-key)" https://localhost:8443/api/me
   ```

   | Call | Expected |
   |---|---|
   | without a key, through the gateway | `401` from the gateway |
   | with the key | `200` and the caller's identity |
   | directly on the application's port, without the header | `401` from the application |
   | `POST /api/items` with a key without `items:write` | `403` |

   All four must hold before adding features.
5. **Add features.** Each endpoint names the scope it needs. Route-level rules belong to the gateway
   (`opngw-config`), fine-grained ones to the application.
6. **Write the tenant configuration** from `assets/opngw.yaml` (`format: 1`) and deploy it
   (`opngw-config`). Set `OPNGW_POOL_ID` to the pool's id, which exists after the first apply. If
   opngw also hosts the repository, `opngw.yaml` there is the application manifest (below): save
   the tenant configuration under another name, such as `opngw-config.yaml`.
7. **Before production** go through the checklist below.

## Checklist before production

- [ ] The application is not reachable from outside except through the gateway.
- [ ] The four calls of step 4 behave as listed, against the real gateway.
- [ ] Every route has the narrowest `access`; `public: true` only where it is meant.
- [ ] `oauth`/`zero_trust` name a user directory the tenant has (by name); otherwise the route stays offline.
- [ ] `rate_limits` on every route, stricter on public ones (`opngw-protection`).
- [ ] `waf: { mode: block }` after a period in `monitor`; `schema` from the OpenAPI document.
- [ ] mTLS to the targets (`tls: true`) if the network between them is shared (`opngw-certificates`).
- [ ] API versions from the first release (`opngw-versions`).
- [ ] `opngw config apply --dry-run` runs on every merge request.
- [ ] Logs use `X-Request-Id`, so gateway and application entries can be matched (`opngw-operations`).

## What the application receives

- `X-Opngw-Identity` (not on `public` routes), `X-Request-Id`, `X-Forwarded-For`,
  `X-Forwarded-Proto: https`, `X-Forwarded-Host`.
- Client-supplied `X-Opngw-*` and forwarding headers are removed or replaced. The
  header with the caller's credential is removed on authenticated routes.
- The full path, unless the route has `strip_prefix: true` or a `rewrite`. A version segment such as
  `/v2` is always removed.

Public routes carry no identity, so the application cannot tell the caller apart there. Keep them
read-only, or put a user login of the application itself behind them.

## Hosting the application on opngw (M18, in progress)

opngw also builds and runs applications from a repository. The repository carries an application
manifest `opngw.yaml` with `version: 1`: components (`api`, `application`, `workflow`, `worker`)
with a build context and Dockerfile, an image or a preset, ports, replicas, resources, health checks,
volumes, variables, secret names (never values), dependencies, routes in the normal route model and
environments. A `worker` has no route: a queue consumer, or with `port` and `protocol: tcp` a
service only other components reach; with `replicas: 0` it is only built, and other components
get its image as `${OPNGW_IMAGE_<component>}`. An `isolate` (ADR-0086) runs a Workers-style module
(`export default { fetch(request, env) }`) in workerd instead of a container: `isolate: { main:
index.js, compatibility_date: YYYY-MM-DD, compatibility_flags: [...] }`, the bundle in `/worker`
of the built image, routes like an `api`, `resources.memory` 16Mi–512Mi; no port, start, release,
health, volumes, preset, or replicas other than 1. SQLite and bucket bindings are D1/R2-like
objects in `env`; PostgreSQL bindings are not available in isolates yet. Deploying isolates needs
a runner from agent 0.1.5 with `--workerd-image`, else `409 no_isolate_runner`. Check the file offline with `opngw app validate`; every
problem comes with line and column. Format and examples: [The application manifest](https://developers.opngw.com/developers/applications/manifest).
Cron and workflows on demand (ADR-0087): `triggers: { cron: ["*/15 * * * *"] }` (≤ 8, five
fields, UTC) on a component with an HTTP port or an isolate; the runner sends `POST
/.opngw/v1/scheduled` `{"cron", "scheduled_time"}` with `authorization: Bearer
$OPNGW_INVOCATION_TOKEN` (check it in constant time); an environment with scale to zero wakes
for it and sleeps 30 s after. `kind: workflow` needs `port` (or `isolate:`), `workflow: { api,
retries (default 3), timeout }`; it runs only while it has work. The engine calls `POST
/.opngw/v1/workflow` with `{instance: {id, params}, steps: {<name>: {output}|{attempts}|{error,
attempts}}}`; answer `{steps: [{name, output}], next: {kind: continue|sleep{name, until}|wait{name,
event, timeout_ms}|retry{name, error, retries{limit, delay_ms, backoff}}|complete{output}|fail{error}}}`.
The engine counts attempts itself: at most 100 retries per step, at least 1 s between attempts
(`delay_ms: 0` is 1 s); after the last one the next call carries `{error, attempts}` and the SDK
throws it (catchable) — answering `retry` for that step again ends the instance `errored` with
`retries_exhausted: step "<name>" …`. An instance is called at most 10,000 times (`calls` on the
instance; then `errored`, `invocation_limit: …`); retry or restart resets the count.
Instances: `POST …/applications/{id}/environments/{env}/workflows/{name}/instances` `{id?,
params}` (needs `workflow.api`), `GET …/instances[/{instance}]` (`{instance}` = UUID or the id),
`POST …/{instance}/events` `{type, payload}`, `POST …/{instance}/terminate|pause|resume|restart`,
`POST …/{instance}/retry` (an `errored` one again from its failed step), `GET …/{instance}/history`
(what happened, paged by `cursor`); cron fires `GET …/applications/{id}/triggers`, configured
triggers with their next fire `GET …/environments/{env}/cron`. From code (ADR-0091): a `kind: workflow` resource
(below) — `env.flow.create({ id, params })`, `get(id)` → `status()` (Cloudflare's `queued`,
`running`, `waiting`, `paused`, `waitingForPause`, `complete`, `errored`, `terminated`),
`pause()`, `resume()`, `terminate()`, `restart()`, `sendEvent({ type, payload })`; ids 1–100 of
`[A-Za-z0-9_-]`, unique per workflow (`409 instance_exists`). Runners
need the agent release with the `Invocations` stream. Guide: [Cron and
workflows](https://developers.opngw.com/developers/applications/workflows).
Queue consumers (ADR-0090): `triggers: { queues: [jobs] }` or `[{ queue, batch_size (1–100, 10),
max_wait (0–60s, 5s), retries (0–100, 3), retry_delay (0–12h, 0), dead_letter: <queue>,
concurrency (1–10, 1) }]` on a component with an HTTP port or an isolate (not a workflow); one
consumer per queue. The runner sends `POST /.opngw/v1/queue` `{"version": 1, "queue", "messages":
[{id, timestamp, attempts, content_type, body}]}` with the invocation token; answer `{"ack": [id],
"retry": [{id, delay_seconds}]}` (ids in neither are acknowledged; any non-2xx retries the batch).
Email handlers (ADR-0111): `triggers: { email: true }` on a component with an HTTP port or an
isolate (not a workflow); a routing rule with `action: worker` names it. The runner sends `POST
/.opngw/v1/email` with the invocation token and `{"version": 1, "from", "to", "subject", "text",
"html", "headers", "attachments", "raw" (base64), "auth"}`; answer `{}` or `{"reject": reason}`,
`{"forward": [{to, headers}]}` (verified destinations only), `{"reply": [{subject, text, html}]}`.
Non-2xx or a timeout (60 s) makes the sender retry, so the handler must be idempotent.
Isolates export `queue(batch, env, ctx)` (Workers' `MessageBatch`: `ack()`, `retry()`,
`ackAll()`, `retryAll()`); containers use the SDK's `handleOpngw(req, { queue })` /
`opngw.Invocations{Queue: …}` (Go) / `opngw.Invocations(queue=…)` (Python) /
`Invocations::new().queue(…)` (Rust) / `new Invocations { Queue = … }` (C#) /
`Invocations.builder().queue(…)` (Java). At least once; order of sending with `concurrency: 1` and no
retries. Guides: [KV](https://developers.opngw.com/developers/kv),
[Queues](https://developers.opngw.com/developers/queues).

Presets (ADR-0101): `preset: nextjs|astro|vinext|angular|static|go|fastapi|hono|express` builds
without a Dockerfile (generated: Node 22 with the lock file's package manager and the `build`
script; static via BusyBox httpd from `dist`/`build`/`out`/`public`; Go distroless; FastAPI
`uvicorn main:app`); `build.command` and `start` override the steps, `build.dockerfile` or
`image` replace the preset. Needs a runner from agent 0.1.6. Without `opngw.yaml`,
`POST …/applications/detect` `{"repository", "branch", "path", "installation_id"}` suggests a
preset and returns a starter manifest (for a Workers project: preset `wrangler`, kind `isolate`,
the translation, `framework` and `diagnostics`).

`preset: wrangler` (ADR-0122) builds a Workers project without `opngw.yaml`: the Wrangler file is
translated on every deployment and the code runs unchanged; what each key and binding becomes,
the runtime APIs and the CLI flow are in [references/workers.md](references/workers.md).

Live logs, deployment events and container and request metrics (ADR-0102, ADR-0158):
[references/metrics-and-apis.md](references/metrics-and-apis.md). `opngw environments` lists them.

Hosts of an environment (ADR-0137): `environments.<env>.hosts: { example.com: example.lab }` serves
route hosts and the `domain` of a `kind: oidc` resource equal to or under a key with that suffix
replaced (`api.example.com` → `api.example.lab`, `*.example.com` → `*.example.lab`; longest key
wins; a host already under the value stays). The deployment stores the manifest rendered for its
environment, so routing, certificates, redirect URIs and a directory opngw creates follow. URLs in
`env` are not rewritten: override them under `environments.<env>.components`. On installations
whose own PKI issues route certificates, containers trust its root CA
(`/etc/opngw-trust/opngw-root-ca.pem`, `NODE_EXTRA_CA_CERTS`, `SSL_CERT_DIR`). DNS for them:
`environments.<env>.dns: { provider, zone }` publishes the route hosts through a tenant DNS
provider after every deployment (ADR-0168 §3, [references/dns.md](references/dns.md)).

Previews (ADR-0100): with automatic deployment on and an environment `pull_requests: true`, every
pull request against the connected branch deploys its head (with the head's `opngw.yaml`) as
`<env>-pr-<n>`, served on `pr-<n>-<host>` for each route host (one wildcard DNS record covers
them; wildcard routes have no preview); closing or merging removes it, forks are never deployed.
A preview copies the base environment's asked secrets and variables; every resource of a preview
is its own (no resource kind blocks previews). List environments, previews, URLs and deployments with
`GET …/applications/{id}/environments`; remove one with `DELETE …/applications/{id}/previews/{n}`;
open one without GitHub with `PUT …/applications/{id}/previews/{n}` `{"branch", "base"?, "title"?,
"images"?}` (stored manifest, `config:deploy`).

Database branches (ADR-0120): each `kind: sqlite` and `kind: postgres` (run by opngw, not
`database:`/external) resource of a preview is a branch of the database of the environment the
pull request's base branch deploys (usually production), made at the preview's first deployment;
the preview's deployment stays `pending` until its branches are ready, so its release step runs
the pull request's migrations on them. `branch: schema` (default: tables, indexes, views,
triggers plus the rows of migration history tables such as `_prisma_migrations`,
`__drizzle_migrations`, `d1_migrations`, `schema_migrations`; no other rows — production data is
personal data, GDPR Art. 25(2)), `branch: copy` (every row; SQLite copied on the database node,
needs agent 0.1.6; PostgreSQL `pg_dump`/`pg_restore`, at most 5 GiB) or `branch: empty`. Seed
test data in the release step. Timeouts: SQLite 10 min, PostgreSQL 60 min, then the deployment
fails with the reason (the next push retries). At most 10 previews with branches per app
(`422 branch_quota`). The environments view lists a preview's `databases`: resource, kind,
mode, status (`pending`/`copying`/`ready`/`failed`/`removing`), `source_environment`,
`branched_at`, message. Closing the preview deletes its SQLite branches (and KV/queues) and drops
PostgreSQL branches before the environment goes (then their backups).

Buckets and sign-in in previews (ADR-0120 addendum): each opngw `kind: bucket` gets its own bucket
and key; `branch: empty` (default) or `branch: copy` (server-side copy of the base's current
objects before the release step, at most 1 GiB and 10,000 objects; `schema` is refused). A
`kind: oidc` resource gets `branch: empty` (default: an own empty user directory
`<directory>-<app>-pr-<n>` on `pr-<n>-<app>-<base directory host>`, sign-up/passwords/MFA policy
of the base, no people) or `branch: shared` (an own client in the base directory; real accounts
sign in to unreviewed code — only for trusted authors); `copy` is refused. Redirect URIs are the
preview's hosts. Durable Objects, KV, queues and workflow instances of a preview are its own and
empty. The environments view lists buckets and sign-in under `resources` (with `target`, the
preview's bucket/directory/client, and `bytes` copied). Closing the preview deletes its buckets
with objects and keys, its directory or client, workflow instances and object records; runners
on agent 0.1.6 remove its volumes (PostgreSQL's after its backups are deleted).

Scale to zero (ADR-0085): `environments.<env>.
scale_to_zero: { idle: 15m }` (1m–24h) stops the environment's routed, volume-less `api`,
`application` and `isolate` components after that long without a request; the next request waits for a cold
start (503 with `Retry-After: 5` after 30 s). Sleeping isolates stay loaded, unrouted, in their
tenant's warm isolate host and wake in milliseconds; the host stops after the runner's
`--isolate-host-idle` (default 30m) with all its isolates asleep (ADR-0086 addendum). A container
component's Durable Object class host stays while asleep, stops after the runner's
`--class-host-idle` (default 30m) without events, and starts again for an event or 15 s before an
alarm (ADR-0121 §2). `scale_to_zero: false` on a component keeps it
running (in-process cron, queue consumers), `true` adds one with volumes or without routes. The
environment's components stop and wake together; databases and bindings never sleep. Nothing
written inside a container outside volumes survives a sleep. State and cold starts per
environment: `GET /api/v1/tenants/{tenant}/applications/{id}/scale`.

`isolation: sandboxed` on a container component runs it (services, release steps, class host)
under gVisor on a runner that verified it (ADR-0169). The default is `standard`. If no runner is
verified, the deploy fails with `sandbox_unavailable`, unless the policy is `preferred`. Isolate
components cannot ask for it (`sandbox_unsupported`).

Route options and OpenAPI (ADR-0082): a route takes `timeout` (1s–300s), `retries` (1–5, requests
without a body), `max_body` (1Ki–1Gi), `websocket: true` and `cors: { origins, credentials, … }`.
An `api` component names its contract with `openapi: ./openapi.yaml` (relative to its build
context) or `{ path, validation: block | monitor | off }`; each deployment reads it from the
repository (a connected repository is required), refuses a missing or invalid one, and the gateway
validates requests against it (`block`: 400). As deployed: `GET …/environments/{env}/openapi/{c}`
(`?version=`); versions and portal: `GET …/apis` (references/metrics-and-apis.md). Replicas change
without a commit: `PUT …/applications/{id}/replicas` `{"environment", "component", "replicas"}` (`null` hands it
back to the manifest; `GET …/replicas` lists manifest value, override and what runs).

Containers run on runner nodes ([Runners](https://developers.opngw.com/operators/runners)): images pinned by digest, no privileges,
one private network per application environment (reach other components by name, or by
`<component>.<application>.internal` / `<component>.<environment>.<application>.internal` for
your own environments on the same runner; `smtp.opngw` is the SMTP submission host), `start`
replaces the image's `CMD`, and `OPNGW_APPLICATION`, `OPNGW_ENVIRONMENT`, `OPNGW_COMPONENT` and
`OPNGW_REPLICA` are set. `OPNGW_COMPONENTS` (ADR-0162, agent ≥ 0.1.6) lists the sibling
components with a port, `{"version":1,"components":{"api":{"host","port","protocol","url"}}}`
(no `url` for `tcp`; no workflows, isolates, build-only workers or databases); the SDKs read it
(`component("api").url` / `.address` as gRPC target) — use it instead of hard-coding ports; the
names never resolve in browsers. Each component also has an identity
(`spiffe://opngw/component/<app id>/<env>/<component>`, ADR-0162): containers find
`tls.crt`/`tls.key`/`ca.pem` in `/etc/opngw-identity` (`OPNGW_IDENTITY_DIR`), isolates the
bindings `OPNGW_IDENTITY_CERT`/`_KEY`/`_CA`. To prove who calls, sign with
`callerToken("pay")` (isolates: `await isolateCallerToken(env, "pay")`), send
`Authorization: Opngw-Identity <token>`, and check it in the target with `verifyCaller(token)`;
`callers: [<app>, <app>/<component>]` decides who passes (default: only siblings, always within
the same environment). It is checked by the receiving code, not by the network. Listen on the declared port on all interfaces of the container. Without
`resources` a container gets 1 GiB of memory and one CPU core. With the host firewall
(`opngw-install`) an environment reaches its own components, the internet and public addresses,
not other tenants, the host or private ranges; other applications only through the gateway.
Readiness checks pass on any 2xx/3xx and must not depend on the `Host` header (they come from the
runner's internal address).

Declare secrets opngw creates (`secrets: { db-password: { generate: password } }`), computes
(`database-url: { value: "postgres://u:${db-password}@db/app" }`) or asks for (only a
`description`), and settings under `variables` used as `${NAME}` in `env`; never commit values.
What an environment still needs: `GET …/applications/{id}/inputs`; a deployment without it fails
with `422 missing_inputs`. Verify `X-Opngw-Identity` against `${OPNGW_IDENTITY_AUDIENCE}` (the
component's pool) and the JWKS at `https://<host>/.well-known/opngw/jwks.json`.

SQLite as on D1: FTS5 full-text search and read replicas with D1's Sessions API
(`withSession`, bookmarks, ADR-0125); details in [references/sqlite.md](references/sqlite.md).

SQLite first (ADR-0083 addendum): starter manifests (`POST …/applications` with `starter`, the
wizard, `…/applications/detect`) declare `db: { kind: sqlite }`; `starter.database` is `sqlite`
(default), `postgres` or `none`. Pick `kind: postgres` only for many concurrent writers,
interactive transactions, row-level security, PostgreSQL features (`jsonb`, extensions,
`LISTEN`/`NOTIFY`) or an existing PostgreSQL schema; Strata keeps queries portable (docs:
https://strata.opngw.com). Relations (`many(t, { through: joinTable })` for many-to-many) load
with `db.query.<t>.findMany({ with })`; upserts are `onConflictDoUpdate`/`onConflictDoNothing`;
`db.batch([...])` is one request (one transaction) on the SQLite binding; portable defaults
`defaultGenerator("uuidv7" | "ulid" | "nanoid" | "uuid" | "now")` run in TS and Go (`$defaultFn`
is TS-only). Go components get typed code from the same schema: `strata generate go --out ./db
--package db` (runtime: package `github.com/benouarets-dev/opngw-sdk/strata`, on the SQLite
binding or `database/sql` with pgx): `db.<T>Rel.<R>.With(…)` loads relations,
`strata.Select(ctx, strata.From(q.T).LeftJoinRel(…), …)` joins into your struct,
`q.T.Upsert(ctx, v, db.<T>On<Cols>.DoUpdate(…))`, `q.Batch()` … `Run(ctx)`, `json().goType("pkg.T",
"import/path")` types JSON columns; `WithTenant` sets `app.tenant_id` for row-level security.

Resources, one per name, created per environment on the first deployment. Buckets, SQLite,
standalone PostgreSQL, KV namespaces, queues and workflow bindings are bindings: reachable only inside the installation, under the resource's
name in the environment's network (no component may have that name; `opngw…` names are reserved):

| Resource | Gives |
|---|---|
| `files: { kind: bucket }` | Own bucket and a key for it alone: `${files-bucket}`, `${files-endpoint}` (`http://files`, the binding in the environment's network), `${files-region}`, `${files-access-key-id}`, secret `files-secret-access-key` (S3 SDKs, path-style). Writes beyond the tenant's quota: `403 QuotaExceeded` |
| `db: { kind: sqlite }` | `${db-url}` (`http://db/v1/databases/<id>/query`; POST JSON `{"sql", "params"}` or `{"batch": […]}`, one transaction per request), `${db-database-id}`, secret `db-token` (bearer token); 1 GiB limit at the start |
| `db: { kind: postgres, version: "18" }` | Instance `db` (16, 17 or 18) in the environment's network; `${db-host}`, `${db-port}`, `${db-database}`, `${db-user}`, `${db-owner-user}`; secrets `db-url` (application role, row-level security applies), `db-owner-url` (owner, for migrations), `db-password`, `db-owner-password`, `db-superuser-password`; `depends_on: [db]` waits for it; `grants: explicit` gives the application role no rights on the owner's tables, sequences and functions (the migrations grant them); `owner: bypass-rls` lets the owner bypass row-level security (admin commands across tenants; applied on every start) |
| `db: { kind: postgres, database: orders }` | Binds the tenant's standalone database `orders` (console → Databases): the same values as an own instance except `db-superuser-password`, with `${db-host}` = `db` (the binding); no `version`, `grants` or `owner`. The database can't be deleted while bound |
| `db: { kind: postgres, extensions: [vector, postgis, pg_trgm] }` | Extensions from opngw's allow-list, created by the superuser at every start (ADR-0126); `vector`/`postgis` need opngw's PostgreSQL image. List and Strata's `vectorIndex`: [references/vectorize.md](references/vectorize.md) |
| `db: { kind: sqlite, changes: { tables: [orders], retention: 1d } }` | Change stream of a SQLite or opngw-run PostgreSQL resource (ADR-0128): insert/update/delete events with `type`, `table`, `record`, `old_record` (primary key), `primary_key`, `cursor`; `GET …/environments/{env}/changes[/{db}/events?after=]`; `changes.webhooks: [{ name, tables, events, queue | workflow }]` deliver them at least once into a queue or workflow. Details: [references/database-changes.md](references/database-changes.md) |
| Editor, structure, advisors, manual branches | Browse and query, the table/relation/policy editor with generated SQL and `dry_run` (`opngw db schema`, `index`, `fk`, `rls`, `policy`), advisors and query logs, manual branches without a preview (`opngw db branch`), database regions: [references/database-editor.md](references/database-editor.md) |
| RLS with the caller's identity (PostgreSQL) | `auth.uid()`, `auth.jwt()`, `auth.role()`, `auth.has_scope()` in every opngw-run instance (ADR-0129); set claims per transaction with the SDK's `claimsStatement(identityClaims(identity))`; policies `USING (owner_id = (SELECT auth.uid()))`. Details: [references/rls-claims.md](references/rls-claims.md) |
| `embeddings: { kind: vectorize, dimensions: 768, store: db }` | Vector index like Cloudflare Vectorize in the PostgreSQL resource `store` (ADR-0126): `env.embeddings.query(vector, { topK, filter })`, `upsert`, `getByIds`, `deleteByIds`, `describe`; details: [references/vectorize.md](references/vectorize.md) |
| `config: { kind: kv }` | KV namespace like Workers KV (own database, 1 GiB): `env.config.get/getWithMetadata/put/delete/list` (SDK, RPC `/v1/kv/config/…`); strongly consistent, `cacheTtl` (≥ 30 s) caches on the runner; keys ≤ 512 B, values ≤ 2 MiB, metadata ≤ 1 KiB JSON, expiration ≥ 60 s; no variables or secrets. Browse: `…/environments/{env}/kv/config/keys|values/{key}` |
| `jobs: { kind: queue, delivery_delay: 0s, retention: 4d }` | Queue like Cloudflare Queues (the environment's queues share one database): `env.jobs.send(body, { contentType, delaySeconds })`, `sendBatch` (≤ 100 messages, 256 KiB; a message ≤ 128 KiB), pull consumers `pull()` / `ack()`; consumed by a component's `triggers.queues`; state and deliveries `…/environments/{env}/queues[/{name}[/deliveries|messages|purge|redrive]]` (messages and deliveries paged by `cursor`; `redrive` moves dead letters back) |
| `images: { kind: images, origins: [cdn.example.net] }` | Image transformations like Cloudflare Images (ADR-0131): `/cdn-cgi/image/<options>/<source>` on the application's hosts (cached by the gateways) and `env.images.input(stream).transform({ width }).output({ format })`, `info()`; details: [references/images.md](references/images.md) |
| `stream: { kind: stream }`, `media: { kind: media }` | Videos like Cloudflare Stream (ADR-0131): the REST API in Cloudflare's paths (`/client/v4/accounts/<tenant>/stream`), tus and direct creator uploads, HLS/DASH on the Stream host, signed URLs, the webhook; `env.stream.video(id).details()`, `env.media.input(stream).transform({ width }).output({ mode: "frame" })`; details: [references/stream.md](references/stream.md) |
| `mgmt: { kind: management_access, scopes: [people:read, people:manage], directory: auth }` | The application's own management API token for the people of the `kind: oidc` resource `auth`'s directory (ADR-0138): `${mgmt-url}`, `${mgmt-tenant-id}`, secret `mgmt-token`; the first deployment waits for a person's approval; details: [references/management-access.md](references/management-access.md) |
| `rooms: { kind: durable_object, class_name: ChatRoom, component: chat }` | Durable Object namespace (ADR-0091, ADR-0121). `component` is an isolate (`chat` exports `class ChatRoom extends DurableObject` from `cloudflare:workers` or `@opngw/sdk/workers`; runtime `isolate`, workerd's object host) or a container component with an HTTP port (`kind: api`/`application`/`worker`; runtime `container`: a class host, one more container of the component's image with `OPNGW_OBJECT_HOST=1`, agent ≥ 0.1.6 on the runner or the deployment is `422`). Every component but workflows gets `env.rooms` (`getByName`, `idFromName`, `newUniqueId`, `get`; stubs with `fetch` and RPC); `OPNGW_BINDINGS` carries `runtime` and `unique_key` (ids are HMACs of it, the same in every SDK). SQLite storage per object (`ctx.storage.sql`, KV API), alarms, WebSocket hibernation (`ctx.acceptWebSocket`). The environment stays on the runner holding the objects (`409 object_storage_unavailable` if it is gone); a deployment restarts its objects (WebSockets close). Hosts: `GET …/environments/{env}/objects/hosts` |
| `flow: { kind: workflow, workflow: checkout }` | Starts and steers instances of the manifest's workflow component `checkout` from code (ADR-0091): `env.flow.create/createBatch/get` (SDK, RPC `/v1/workflow/flow/instances[/{id}[/pause\|resume\|terminate\|restart\|events]]`), in containers and isolates; no `workflow.api` needed; the binding counts as the workflow's trigger. The proxy reaches the control plane's bindings API (`[hosting.bindings] control`) through the gateways with the environment's workflows token, a generated secret no component gets |
| `mail: { kind: email, allowed_sender_addresses: [noreply@example.com], allowed_destination_addresses: [ops@example.com] }` | Sending mail like Cloudflare's `send_email` (ADR-0108 §8, ADR-0117): `env.mail.send({ from, to, cc, bcc, replyTo, subject, text, html, headers, attachments: [{ content, filename, type, disposition, contentId }] })` with addresses as strings or `{ email, name }`, or a raw message (Cloudflare's `new EmailMessage(from, to, raw)` from `cloudflare:email`, `RawEmail` elsewhere), `sendRaw(from, to, raw)` → `{ messageId }` / `EmailSendResult` in every language; `status(messageId)` (SDK, RPC `/v1/email/mail/send`, `/send_raw`, `/messages/{id}`). From must be on a verified sending domain of the tenant; `allowed_sender_addresses` (addresses or domains), `destination_address` (one fixed recipient) or `allowed_destination_addresses` limit it; no field: unrestricted. Limits: 50 recipients, 32 attachments, 25 MiB. Errors carry Cloudflare's `E_*` codes (`EmailSendError` / `ErrEmail` / `ErrorKind::Email`): `E_SENDER_NOT_VERIFIED`/`E_RECIPIENT_NOT_ALLOWED` 403, `E_RECIPIENT_SUPPRESSED`/`E_VALIDATION_ERROR` 400, `E_RATE_LIMIT_EXCEEDED` 429 with `Retry-After`. The proxy reaches the control plane's bindings API with the environment's email token, a generated secret no component gets; needs `[email]` |
| `rtc: { kind: realtime }` | WebRTC without a third-party provider (ADR-0154–0156): `env.REALTIME.generateIceServers({ ttl })` (TURN through opngw's edges, Cloudflare's `iceServers`), Cloudflare Realtime SFU calls (`newSession`, `newTracks`, `renegotiate`, `closeTracks`, `newDataChannels`, `getSession`) and meetings like RealtimeKit (`createMeeting`, `addParticipant(id, { name, presetName, customParticipantId })` → `token`); clients join with `@opngw/realtime-kit` (`<opngw-meeting token>` or `RealtimeKit.init({ authToken, baseURI })`) or `@opngw/realtime-kit-react-native`. The environment's TURN key and SFU app are created on first use; dev runtimes answer 501 |
| `events: { kind: analytics_engine, binding: EVENTS, dataset: page_views }` | Events like Workers Analytics Engine (ADR-0140); Wrangler `analytics_engine_datasets` maps 1:1. `env.EVENTS.writeDataPoint({ blobs, doubles, indexes })` (fire-and-forget; 20 blobs ≤ 16,000 bytes, 20 doubles, 1 index ≤ 96 bytes, Cloudflare's errors; `flush()` outside isolates) in every SDK language; the dataset is the tenant's (one SQLite database per tenant), queried with Cloudflare's SQL API `POST /client/v4/accounts/<tenant>/analytics_engine/sql`; no sampling, kept 92 days by default; dev runtimes store rows in `state.sqlite` |
| Pipelines streams, sinks and pipelines (tenant objects, no manifest entry) | Like Cloudflare Pipelines (ADR-0159): Cloudflare's `pipelines/v1` API (`/client/v4/accounts/<tenant>/pipelines/v1/{streams,sinks,pipelines}`, Wrangler with `CLOUDFLARE_API_BASE_URL`), `POST` a JSON array to a stream's `endpoint` (`/api/v1/pipelines/streams/<id>/ingest`, token with `pipelines:send` unless `http.authentication: false`), SQL `INSERT INTO <sink> SELECT … FROM <stream>` run on SQLite per batch, Parquet or (gzip) NDJSON files rolled into a tenant bucket every `rolling_policy.interval_seconds`, or `r2_data_catalog` sinks appending to Iceberg tables of the bucket's REST catalog (`POST …/r2-catalog/<bucket>/enable`, REST catalog `/api/v1/tenants/<tenant>/iceberg/<bucket>/v1/config` and the spec's other paths), R2 SQL over them (`POST /api/v1/tenants/<tenant>/r2-sql/query/<bucket>`, also R2 SQL's `/accounts/<tenant>/…` shape); details: [references/pipelines.md](references/pipelines.md) |
| Turnstile (no resource; widgets per tenant) | Bot protection for forms like Cloudflare Turnstile with a proof of work (ADR-0160): `api.js` and `siteverify` under `/turnstile/v0/` on the installation's challenges host, widgets via console or `/client/v4/accounts/<tenant>/challenges/widgets`, Cloudflare's test keys; details: [references/turnstile.md](references/turnstile.md) |
| `browser: { kind: browser }` | Headless Chromium like Cloudflare Browser Run (ADR-0130): a container per session on the runner, none while idle. Isolates: `puppeteer.launch(env.BROWSER)` from `@cloudflare/puppeteer` / `@cloudflare/playwright`, `env.BROWSER.quickAction("pdf", { url })`; containers: SDK `browser("browser")` with `acquire`, `webSocketUrl`, quick actions. Tenant limits (concurrent sessions, new per minute, keep-alive, quick actions); details: [references/browser.md](references/browser.md) |
| `payments: { kind: service, application: billing, component: api }` | Another application of the tenant (`environment:` defaults to the caller's) without a public route: `http://payments/…` in the environment's network, `env.payments.fetch()` (SDK, RPC `/v1/service/payments/…`), `${payments-url}`; the target gets `x-opngw-caller: <app id>/<env>` and may limit callers with `callers: [shop]` (or `shop/web`, checked with caller tokens) |

Look into a bucket without a key: console → Storage → bucket (folders, upload, download,
metadata, usage), or `opngw storage ls media/`, `opngw storage cp photo.jpg s3://media/photos/`,
`opngw storage cp s3://media/a.txt -`, `opngw storage rm media/a.txt` (management API
`…/storage/buckets/{name}/objects|object|uploads|usage`).
Versioning and lifecycle rules: console → bucket → Settings,
`…/storage/buckets/{name}/versioning|lifecycle`, or S3 `PutBucketVersioning` /
`PutBucketLifecycleConfiguration` (storage nodes with opngw-storage 0.1.1 or later).
Public buckets as on R2 (ADR-0127; only `GET`/`HEAD` of objects, never listings or writes, query
ignored): `PUT …/storage/buckets/{name}/domains/managed {"enabled": true}` serves
`https://<bucket id>.<public bucket domain>` (rate limited, not cached; `503` when the
installation has no managed domain); `POST …/domains/custom {"domain", "min_tls": "1.2"|"1.3",
"cache": {"enabled", "default_ttl_seconds", "max_ttl_seconds"}}` adds a host, active at once under
a verified organization domain, else after the TXT record `_opngw-verification.<host>` and
`POST …/domains/custom/{domain}/verify`; `PUT`/`DELETE …/domains/custom/{domain}`. Bucket policy (ADR-0127 addendum; `{}` = defaults): `opngw storage policy media [--set file.json]`
or `GET`/`PUT …/storage/buckets/{name}/policy` with `public_prefixes` (public hosts serve only
those keys, others `404`), `signed_urls {enabled, methods (GET|HEAD|PUT|DELETE), prefixes,
max_expires_seconds ≤ 604800}` and one R2-style `cors {allowed_origins, allowed_methods,
allowed_headers, expose_headers, max_age_seconds}` (public hosts: GET/HEAD part; S3 endpoint:
all, for uploads from a page). Signed URLs (presigned S3 at the public S3 endpoint, no
credentials): `opngw storage sign s3://media/up/a.png -X PUT --expires 300` or `POST
…/signed-urls {"method", "key", "expires_seconds"}` (`403 policy`, `409 no_public_endpoint`);
`opngw storage revoke-signed media` (`POST …/signed-urls/revoke`) voids every URL issued before.
Per-user paths: the app checks its session and signs under `users/<id>/`. PostgreSQL
keeps its image until a minor upgrade is planned: `…/postgres/{instance}/upgrades` (export first,
rollback when the new image does not come up).

With bindings or PostgreSQL every component also gets `OPNGW_BINDINGS_URL`
(`http://opngw-bindings`, the SDK endpoint: no credentials needed), `OPNGW_BINDINGS`
(`{"<name>": {"kind", …}}`, PostgreSQL with `host`, `port`, `database`, `user`) and
`OPNGW_BINDING_<NAME>_PASSWORD` per PostgreSQL resource (runners from agent 0.1.5). Prefer
the SDK over hand-written calls; the contract is ADR-0083 (bindings RPC v1). Six SDKs with the same features and error categories (ADR-0132). TypeScript: `@opngw/sdk` (`env.<name>`). Go: `github.com/benouarets-dev/opngw-sdk` (`opngw.FromEnv()`).
Python (≥ 3.10, no dependencies): `pip install opngw-sdk`, `env = opngw.from_env()` → `env.sqlite/bucket/postgres/kv/queue/workflow/service(name)` with the Go SDK's semantics (exceptions per code: `ObjectNotFoundError`, `KeyNotFoundError`, …; SQLite ints beyond 2^53 as strings, `row.get_int`), `opngw.aio` for async twins, and `opngw.Invocations(scheduled=, queue=, workflow=)` with `.asgi(app)` / `.wsgi(app)` for cron, queue consumers and workflows (`def` or `async def`; `step.do/sleep/sleep_until/wait_for_event` as in Cloudflare Workflows).
Rust (crate `opngw-sdk`, library `opngw`, tokio, MSRV 1.85): `opngw::Env::from_env()?` → `env.sqlite/bucket/postgres/kv/queue/workflow/service(name)?`, async calls returning `opngw::Error` with `kind()` (`ErrorKind::ObjectNotFound`, `KeyNotFound`, …; `.optional()` for `Option`), rows into serde types (`all_as`, `first_as`; big ints read exactly; `first()` is `Ok(None)` without rows), `Invocations::new().scheduled(…).queue(…).workflow(Workflow::new(…))` with `handle(…)` or `.layer()` for axum/tower (feature `tower`); steps are `step.run` (`do` is a keyword), `sleep`, `sleep_until`, `wait_for_event`.
.NET (`Opngw.Sdk`, net8.0+, Task-based: every network call `…Async` with a `CancellationToken`): `Env.FromEnvironment()` → `env.Sqlite/Bucket/Postgres/Kv/Queue/Workflow/Service/DurableObject(name)`, `OpngwException` subclasses per code (`OpngwKeyNotFoundException`, …), `new Invocations { Scheduled, Queue, Email, Workflow, Objects }` via `app.UseOpngwInvocations(…)` (`Opngw.Sdk.AspNetCore`) or `HandleAsync`; `WorkflowEntrypoint` with `DoAsync/SleepAsync/WaitForEventAsync`; class hosts `Opngw.Sdk.Objects` (`new ObjectHost(env).Register<Counter>()`); dev runtime `Opngw.Sdk.Dev` (`DevRuntime.StartAsync`, with workflows, email as `.eml`, vector indexes and images; browser, stream and media answer 501 `unsupported_in_dev`).
Java (`com.opngw:sdk`, Java 21, blocking calls for virtual threads, no dependencies): `Env.fromEnv()` → `env.sqlite/bucket/postgres/kv/queue/workflow/service/durableObject(name)`, unchecked `OpngwException` subclasses, `Invocations.builder()…build()` served by `InvocationsHttpHandler` (JDK `HttpServer`) or `InvocationsFilter` (`com.opngw:sdk-servlet`, Jakarta Servlet 6); steps are `step.run`; class hosts `com.opngw:sdk-objects` (`ObjectHost.builder(env).register(Counter.class, Counter::new)`); dev runtime `com.opngw:sdk-dev` (`DevRuntime.builder()…start()`, with workflows, email as `.eml`, vectors, images). .NET and Java are not on NuGet/Maven Central yet: project reference or `dotnet pack` from opngw-sdk, `mvn install` into `~/.m2`.
Durable Objects: classes in isolates or in a container component's class host with every SDK
(`@opngw/sdk/objects`, Go `…/objects`, `opngw.objects`, Rust feature `objects`, `Opngw.Sdk.Objects`,
`com.opngw:sdk-objects`); stubs from `env.DurableObject/durable_object/durableObject(name)` in every
language.
In every SDK: bucket versions (ADR-0107: `versionId`/`VersionID`/`version_id` on get and head,
`deleteVersion`, `listVersions` by key with a cursor, the version id on put/head); the identity
verifier (`verifyIdentity`/`identityOf` + `remoteIdentityKeys` in TS, `opngw.VerifyIdentity` +
`RemoteIdentityKeys` in Go, `opngw.verify_identity` + `RemoteIdentityKeys` in Python,
`opngw::identity::verify_identity` (feature `identity`) in Rust, `Identity.VerifyAsync` +
`RemoteIdentityKeys` in C#, `Identity.verify`/`Identity.of` + `RemoteIdentityKeys` in Java; tested
against the gateway's format); `meta.last_row_id` exact (TS `number | string`, as Strata's `RowId`,
no cast).
Local development and tests: the dev runtime (`@opngw/sdk/dev` `startDevRuntime`, Go module
`…/opngw-sdk/dev` `dev.Start`, `opngw.dev.Runtime`, Rust feature `dev` `opngw::dev::Runtime`,
`Opngw.Sdk.Dev`, `com.opngw:sdk-dev`): SQLite files/memory, buckets with versions, KV with TTL,
queues with consumers/retries/DLQ, workflows, cron, service and PostgreSQL bindings behind a
bindings RPC server; `env()` for this process, `environ()` for a container; `drain()` on a virtual
clock in tests. `file`/`memory` binding entries work in every SDK (Go: import the dev module).
Bindings are per environment, not per component: the application view (`GET …/applications/{id}`)
says so in each resource's `reach` (`environment`: every component, Durable Objects every
component but workflows; `variables`: only the components in `used_by`) with `reachable_by`, and
each component lists what it can reach in `reaches`; Durable Object resources carry `class_name`,
`component`, `runtime` (`isolate`/`container`) and `language` (`javascript`, or what a class
host's SDK reported; `null` until then), workflow resources `workflow`. `GET …/applications/{id}/environments`
shows each environment's `object_storage` (`runner`, `runner_name`, `available`, `directory` in
the runner's `objects` volume), `null` before its first deployment with Durable Objects.

The database editor, its structure and policy editor, advisors and manual branches:
[references/database-editor.md](references/database-editor.md).

Backups are continuous and kept seven days. Restore to a point in time (every later change is lost;
ask first): SQLite `POST /api/v1/tenants/{tenant}/databases/{id}/restore`, PostgreSQL
`POST /api/v1/tenants/{tenant}/applications/{id}/postgres/{environment}/{resource}/restore`, both
with `{"at": "<RFC 3339>"}`, or in the console. PostgreSQL can also be exported (`pg_dump -Fc`) and
replaced by an import of a dump on the console's Databases page or through
`/api/v1/tenants/{tenant}/postgres/{instance}/exports` and `…/imports` (see opngw-operations).

Durable Objects (ADR-0092) are backed up by their runner every 15 minutes when an object changed
(online, per object; `[hosting] objects_backup_minutes`), kept seven days (the two newest always):
`GET …/applications/{id}/environments/{environment}/objects` (runner, `available`, last check and
error, a pending backup request, and the last restore `{id, backup, requested_at, state: pending |
applied | failed, error, finished_at}`), `GET …/objects/backups?limit=&cursor=` (`id`, `taken_at`,
`files`, `bytes`, `uploaded_bytes`), `POST …/objects/backups` backs up now (within 15 s; the
backup carries the request's id in `request`). Restore (every change after the backup is lost; ask first):
`POST …/objects/restore` with `{"backup": "<id>" | "latest", "runner"?}` rolls the environment out
again and the runner puts the backup in place before the object host starts; poll `GET …/objects`
until `restore.state` is `applied` (agent 0.1.6 on; older runners leave it `pending`). A `failed`
restore (`restore.error`, e.g. the backup bucket unreachable) fails its deployment at once, the
environment goes back to its live version with the data it had; request it again. When the runner that
holds the objects is gone (removed or no longer approved; deployments fail with
`409 object_storage_unavailable`), the same call moves the environment to `runner` (or the least
loaded one), `"backup": "none"` starts the objects empty there; while that runner is still
approved a move is `409 object_storage_available`. Nothing moves by itself.

Sign-in: `auth: { kind: oidc, directory: Shop, domain: id.shop.example }` gives `${auth-issuer}`,
`${auth-client-id}`, `${auth-directory-id}`, secret `auth-client-secret` (directory and web client
made at the first deployment). `component`, `redirect`, `scopes`, `organizations` (`org_id`) and the
directory's `roles`, `groups`, `attributes` (kept by every deployment): [references/sign-in.md](references/sign-in.md).

External: `provider: external` on `bucket`, `postgres` or `mysql` (MySQL only external; SQLite never)
creates nothing and asks per environment for the URL secret `db-url` (`postgres://…` or
`mysql://…`; opngw derives `${db-host}`, `${db-port}`, `${db-database}`, `${db-user}` and
`db-password`) or, for a bucket, the variables `files-bucket`/`-endpoint`/`-region`/`-access-key-id`
and the secret `files-secret-access-key`. Same names as with opngw, so switching is one line. An
external PostgreSQL resource has no `version`, no `db-superuser-password` and no instance for
`depends_on`; its owner values equal the application's. MySQL gives no owner values. opngw keeps
no backups of external resources. Variables are set in the console, with `opngw env add <NAME>`
or with `PUT /api/v1/tenants/{tenant}/applications/{id}/variables/{environment}/{name}`; only
public addresses are reachable from applications.

With GitHub connected (console → Account → GitHub), import a repository without a token and
deploy on every push; a share link is `https://app.<domain>/deploy?repository=<github url>`.
Organization owners and admins connect GitHub once for every tenant of the organization; each
person can also connect their own account, whose repositories they then pick in every tenant they
work in. Deployments through a personal connection stop when that person leaves the tenant, and a
connection that sources still use is only disconnected with `force=true` (ADR-0084).
Every deployment of a connected application reads `opngw.yaml` from the branch again, so manifest
changes are pushed, not edited in the console.
From GitHub in one step: `opngw app import https://github.com/<owner>/<repo> --token-file t` then
`opngw app deploy <app> --wait` builds every component with a `build` section (Dockerfile needed)
and deploys it.

Deploy prebuilt images (guide [Deployments](https://developers.opngw.com/developers/applications/deployments)): `opngw app push -f opngw.yaml`, set every referenced
secret per environment (`printf %s "$VALUE" | opngw app secret set <app> <env> <name>`, or
`--from-file`), then `opngw app deploy <app> --environment production --image
<component>=<registry/name@sha256:…> --wait`. Release steps run first; the new version takes over
only when ready; a failure keeps the previous version. Roll back with **Deploy again** on an
earlier deployment.

From the application's directory (guide [The opngw CLI](https://developers.opngw.com/developers/cli)), after `opngw login`:

```sh
opngw link                                   # .opngw/project.json (git-ignored); app of ./opngw.yaml
opngw env ls -e production                   # secrets (set/missing only) and variables
printf %s "$VALUE" | opngw env add smtp-password -e production   # or a hidden prompt
opngw deploy --prod --wait                   # stores a changed opngw.yaml, follows, prints URLs
opngw logs --follow --since 1h               # container output; --build for the build output
opngw env pull                               # variables to .env.local; secret values are write-only
opngw dev                                    # run locally without Docker on :8787, local bindings
opngw dev --remote                           # the same with a real environment's bindings
```

`opngw dev` and `--remote`: [references/dev.md](references/dev.md).

Never pass a secret value as an argument. `deploy --wait` exits 1 when the deployment fails or is
superseded; `--app <name|id>` replaces the link in pipelines (with `OPNGW_TOKEN`), `--json` gives
data. A live deployment can still carry `warnings` (`routes_withheld`: `directory_unverified`:
routes naming the user directory answer 401 until its domain is verified; `directory_missing`: they
are left out); `deploy` prints them instead of `Ready.`, and the deployment and environment APIs carry
them. An application with a connected repository deploys the `opngw.yaml` of its branch, so
`deploy` does not store the local file then.

A Workers project needs no manifest: `opngw deploy` and `opngw translate` work from the Wrangler
file ([references/workers.md](references/workers.md)).

Every organization has an image registry on `registry.<domain>` (guide [Image registry](https://developers.opngw.com/developers/registry)): images are
`registry.<domain>/<organization-slug>/<path>:<tag>`. People never type a password or token: run
`opngw registry setup registry.<domain>` once (opngw becomes docker's credential helper
`docker-credential-opngw`; the first `docker push` opens the browser to confirm a code, and only a
revocable login is kept), or `opngw registry login registry.<domain>`. Only pipelines use
`printf %s "$OPNGW_TOKEN" | docker login registry.<domain> -u ci --password-stdin` with a
management token holding `registry:push` (or `registry:pull`). `opngw registry repos`, `opngw
registry tags <repo>` and `opngw registry delete <repo>@<digest|tag>` list and delete. Members of the organization
and of its tenants pull; org owners/admins and tenant admins, editors and operators push; only
owners/admins delete. Deploy a pushed image by its digest (`--image
api=registry.<domain>/acme/api@sha256:…`); images of other organizations are refused.
