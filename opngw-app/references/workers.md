# Workers projects on opngw

ADR-0122; every key and diagnostic code: [Wrangler configuration](https://developers.opngw.com/reference/wrangler).

## The build

`preset: wrangler` (ADR-0122, on `kind: isolate` and on `kind: workflow` with `isolate:`) is what
the Wrangler translation writes: a Debian Node 22 build installs, runs the framework's build
(`build.command`, else the `build` script unless it deploys itself), runs the project's own
`wrangler deploy --dry-run --outdir` (framework redirects included) and packs `/worker` (main
module `index.js`) and `/opngw` (static assets with their manifest, D1 migrations). Build
arguments `WRANGLER_CONFIG`, `WRANGLER_MAIN`, `WRANGLER_ENVS`, `WRANGLER_ASSETS`, `WRANGLER_D1`;
the control plane adds `OPNGW_ENVIRONMENT`.

The runner serves the assets (Cloudflare's `html_handling`, `not_found_handling`,
`run_worker_first`, `_headers`, `_redirects`, ETags), applies D1 migrations before the first
request, runs `OPNGW_WORKFLOW_CLASS` (a `WorkflowEntrypoint`) for workflow components and gives
the names in `OPNGW_JSON_VARS` as JSON values. Any resource isolates reach can carry
`binding: DB`: its name in `env` (a JavaScript identifier, unique; default the resource name).

An isolate runs with 128Mi. A Workers project raises it in opngw's own section of the Wrangler
file, `"opngw": { "memory": "256Mi" }` (TOML `[opngw] memory = "256Mi"`): it becomes
`resources.memory` of the worker and its workflows, 16Mi–512Mi as in a manifest (below 128Mi it is
raised). Not in `limits` (Cloudflare's) and not per `env.<name>`; Wrangler only warns about the
section, so the file still deploys to Cloudflare.

## Runtime APIs

- D1 `withSession`, KV bulk `get`, R2 multipart uploads, the Cache API (`caches.default`,
  `caches.open()`: one cache per environment in the runner's memory, Cloudflare's storage rules,
  ranges and conditional matches) and service binding RPC to a `WorkerEntrypoint`
  (`services[].entrypoint` → `resources.<r>.entrypoint`; values JSON can carry: no functions,
  `RpcTarget` stubs or streams) work. D1 `dump()` rejects with `D1_DUMP_ERROR`, as on Cloudflare.
- The runner provides `version_metadata` (the deployment's id and time), `ratelimits` (windows of
  10 or 60 s per isolate and key), `secrets_store_secrets` (the application secret
  `secret_name`), `analytics_engine_datasets` (a SQLite resource `analytics-<dataset>`, rows in
  Analytics Engine's columns) and `mtls_certificates` (secrets `<BINDING>_MTLS_CERT` and
  `_KEY`, PEM).
- `renamed_classes` (and `transferred_classes` from the Worker itself) keep a Durable Object's
  storage (`resources.<r>.storage_class`); `transferred_classes` from another Worker add
  `resources.<r>.application` (that application's key and objects, copied once from its newest
  backup after it stopped running the class: deploy the source without the class first; without
  such a backup the deployment requests one and fails with `waiting for a backup`).
- Wrangler `vectorize` (`binding`, `index_name`) becomes a `kind: vectorize` resource named after
  `index_name` (metric cosine, dimensions fixed by the first write) stored in the project's
  PostgreSQL resource, or in `vectorize` added for it (`store_added`; several: `store_chosen`); see
  [references/vectorize.md](references/vectorize.md).
- Wrangler `browser` (`binding`) becomes a `kind: browser` resource (headless Chromium per session
  on the runner; `remote` ignored); see [references/browser.md](references/browser.md).
- Wrangler `send_email` becomes a `kind: email` resource (the address fields as they are);
  `images` becomes a `kind: images` resource (real transformations and `/cdn-cgi/image/`,
  [references/images.md](references/images.md)); `stream` and `media` become `kind: stream` and
  `kind: media` resources named `stream` and `media` ([references/stream.md](references/stream.md)).
- Wrangler `tail_consumers` (`service`, `environment`; at most 8) become `kind: service`
  resources `tail-<service>` kept out of `env` (`OPNGW_TAIL_CONSUMERS`, `OPNGW_SCRIPT_NAME`): after
  each invocation the consumer's `tail(events)` gets Cloudflare's `TraceItem`s (logs, exceptions,
  outcome, event; credentials `REDACTED`). Best effort, no retries; a tail invocation's own events
  are not passed on; over 1 MiB the logs are dropped (`truncated`).
- Wrangler `worker_loaders` (`binding`) is workerd's Worker Loader (`OPNGW_WORKER_LOADERS`):
  `env.LOADER.get(id, () => ({ compatibilityDate, mainModule, modules, env, globalOutbound }))`
  loads a Worker into the same isolate host; it sees only the `env` given, reaches public
  addresses unless `globalOutbound: null`; no CPU limit per loaded Worker; caches empty on restart.
- Wrangler `dispatch_namespaces` (`binding`, `namespace`, `outbound`; Workers for Platforms):
  a hidden `kind: kv` resource `dispatch-<namespace>` (`OPNGW_DISPATCH`) holds user Workers
  uploaded with Cloudflare's multipart body (`metadata` + one part per module) to `PUT
  /api/v1/tenants/{t}/applications/{a}/environments/{e}/dispatch/{namespace}/scripts/{script}`
  (`GET …/scripts`, `GET`/`DELETE …/scripts/{script}`, `GET …/dispatch`; `config:deploy`).
  `env.<binding>.get(name, {}, { limits: { subRequests }, outbound: {…} })` runs the newest
  upload (fetch, RPC of a default `WorkerEntrypoint`); unknown → `Worker not found.`. Subrequests
  go through the dispatch isolate: `subRequests` enforced, `outbound: { service, parameters }`
  gets them with the original URL and the declared parameters in `env`. User Workers get only
  `plain_text`/`secret_text`/`json` bindings, ≤ 10 MiB, script names `[a-z0-9_-]{1,63}`;
  `cpuMs` not enforced; `wrangler deploy --dispatch-namespace` does not reach opngw.
- Wrangler `pipelines` (`binding`, `pipeline`): a hidden `kind: queue` resource
  `pipeline-<pipeline>` the Worker consumes itself and a hidden bucket `pipelines`
  (`OPNGW_PIPELINES`). `await env.X.send([{…}])` (JSON objects ≤ 128 KiB, ≤ 1 MiB per call);
  batches of ≤ 100 records / 30 s become `<pipeline>/dt=YYYY-MM-DD/hr=HH/<ms>-<id>.json.gz`
  (gzip NDJSON) in the bucket; at least once, 5 retries, no DLQ; no Parquet/Iceberg/SQL/HTTP
  ingest yet.
- Wrangler `containers` (`class_name` of a bound Durable Object class, `image` = registry
  reference or a Dockerfile/build directory `./…` with optional `image_build_context` and
  `image_vars`, `instance_type` lite/basic/standard-1…4 or `{vcpu, memory_mib}`, `max_instances`
  1–20, default 10) → `OPNGW_CONTAINERS`; the class gets `ctx.container` and
  `@cloudflare/containers` works unchanged: one container per object in the environment's
  network. A Dockerfile `image` becomes a build-only component `container-<class>`
  (`kind: worker`, `replicas: 0`) built with each deployment, named in `OPNGW_CONTAINERS` as
  `${OPNGW_IMAGE_container-<class>}`; not for `cloudflare.config.ts` projects. No
  `enableInternet: false`, no outbound interception, no `connect()`.
- Refused with `unsupported_binding`, each naming its ROADMAP item: `ai`,
  `vpc_services`, `unsafe`. Python Workers:
  `python_worker`.

## Runtime compatibility (ADR-0166)

Separate from the configuration check: the build reads the bundle's external imports from
esbuild's metafile and refuses `cloudflare:` modules workerd or opngw cannot run
(`unsupported_runtime_module`, e.g. `cloudflare:ai` until M30), `node:` modules without
`compatibility_flags = ["nodejs_compat"]` (`node_module_without_compat`) and `node:` modules
workerd lacks (`unsupported_node_module`); report in the image at `/opngw/runtime.json`. A new
deployment and the translation check the installation: `binding_unavailable` names what is missing
(storage node for R2, database node for D1, `[hosting.bindings]` for KV/Queues, `control` for
Workflows/Images/Stream/Media/Realtime, `[email]` for `send_email`) and the deployment answers
`422 runtime_incompatible` with `diagnostics`; running deployments are never stopped by it.

## cf CLI projects

A `cloudflare.config.ts`-only project (new vinext) is evaluated by its own Vite build: the dry
run answers `deferred: true` and a provisional manifest until `build_output` (the build's
output with its `opngw:config` lines) is given; deployments translate it after the build, before
anything is provisioned. The pack reads the cf CLI's Build Output (`.cloudflare/output/v1`,
written by the Cloudflare Vite plugin) as the Wrangler configuration it stands for, or a
Wrangler configuration the build wrote. A Wrangler file without `main` and `assets` that the
framework's build completes (SolidStart, Nitro's `deployConfig`) goes the same way (info
`framework_config`, build argument `WRANGLER_DEFERRED=1`). The Dockerfile prints the configuration Wrangler used in a step after
the pack (`node /opngw-pack.mjs --print-config`, never cached: the control plane passes the
deployment as `OPNGW_BUILD`). A cf CLI project without Vite fails the build with
`cloudflare_config_ts`; it needs a `wrangler.jsonc`.

## The CLI

A Workers project (`wrangler.jsonc`, `wrangler.json` or `wrangler.toml`, no `opngw.yaml`; ADR-0122,
guide [Deploy a Workers project](https://developers.opngw.com/developers/applications/workers))
needs no manifest: `opngw link` and `opngw deploy` send the Wrangler file (with `package.json` and
`.dev.vars.example`) to the dry run `POST …/applications/translate`, print the diagnostics grouped
by level with key path and docs link, stop on any error (exit 1, nothing stored or deployed) and
otherwise deploy the translation without writing a file. A deployment the control plane refuses
(`422 wrangler_unsupported`, `422 runtime_incompatible`) is printed the same way.

```sh
opngw translate --host web.example.com       # mapping + opngw.yaml it deploys with + diagnostics; writes nothing
opngw translate --write                      # keep it as ./opngw.yaml (then it wins over wrangler.*)
opngw translate --all                        # monorepo: every directory with a Wrangler file
opngw translate --all --write                # each directory's opngw.yaml (only if all translate)
opngw translate --all --write --force        # also replacing existing opngw.yaml files
```

The dry run answers `mapping` (ADR-0122 addendum 2026-12-07): per Wrangler key path (`wrangler`,
e.g. `d1_databases[0]`, `vars.API_URL`, `env.staging`) the `opngw.yaml` path it became (`opngw`,
e.g. `resources.db`, `components.worker.env.API_URL`, `components.worker.triggers.cron[0]`) or
`null` with the diagnostic `code` that says why; `note`; `application` for service bindings and
tail consumers. Every key has a line; only secret names are imported (`.dev.vars` is never read);
routes never touch DNS. An environment's own `routes`, `triggers`, `name`, build keys or queue
consumers are warning `env_key_ignored` (opngw environments vary by branch, variables and bindings
only).

Monorepos: each directory with a Wrangler file is its own application, connected with its `path`
(relative to the repository root). `--all` honours `.gitignore` and skips `node_modules`,
`.wrangler`, `dist`, `build` and framework output; two directories with one Worker `name` are an
error naming both paths; a service binding to a sibling's Worker is shown with the sibling's
path, any other must exist in the tenant (deploy the called application first).
