# Endpoints

Generated from the code; do not edit. Paths are below `/api/v1`. Roles and token scopes still
apply: reading needs `config:read` or `audit:read`, changing `config:write`, deploying
`config:deploy`; a few endpoints need a tenant admin in the console.

## account

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /token` | The token of this request: its tenant, scopes and expiry (for the command line tool). |  |

## acme

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /tenants/{tenant}/acme-server` | Internal ACME server: directory URL and binding keys. |  |
| `POST /tenants/{tenant}/acme-server/eab-keys` | Creates a binding key for ACME clients of targets. | `EabKeyRequest` |
| `DELETE /tenants/{tenant}/acme-server/eab-keys/{id}` | Deletes a binding key; accounts created with it stop working. |  |
| `DELETE /tenants/{tenant}/applications/{id}/environments/{environment}/acme-key` | Revokes an environment's ACME keys at once: they and their accounts are removed, and so is the key in the environment's secrets. The next deployment makes a new key if a component still has `acme: true`; certificates already issued stay valid until revoked under certificates. |  |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/acme-key` | The ACME key of an application environment. |  |
| `POST /tenants/{tenant}/applications/{id}/environments/{environment}/acme-key/rotate` | Rotates an environment's ACME key: a new key for the components with `acme: true`; the previous one keeps working for 24 hours, then it and its accounts are removed. | `RotateAcmeKey` |
| `GET /tenants/{tenant}/deployments/{revision}/dns-declarations` | Reads the DNS declarations captured with a deployed revision. |  |
| `POST /tenants/{tenant}/deployments/{revision}/dns/apply` | Explicitly applies conflict-free DNS changes for a deployed revision and records an audit summary. Conflicting, unowned, or in-flight entries are never mutated; owned deletions run only when `allow_deletes` is `true`. | `DeploymentDnsApplyRequest` |
| `GET /tenants/{tenant}/deployments/{revision}/dns/preview` | Reads the declarations captured with a revision and compares them with the previous revision. A missing target declaration is a delete candidate only for a still-owned provider record. |  |
| `POST /tenants/{tenant}/deployments/{revision}/dns/preview` | Reads a deployed revision and the provider's current records to show a DNS diff. No DNS mutation occurs and no unowned record is adopted. | `DeploymentDnsPlanRequest` |
| `GET /tenants/{tenant}/dns-declarations` | Reads the editable public DNS declarations of a tenant. |  |
| `PUT /tenants/{tenant}/dns-declarations` | Replaces the editable declarations. This changes no provider records. |  |
| `GET /tenants/{tenant}/dns-providers` | DNS providers of a tenant (DNS-01). |  |
| `POST /tenants/{tenant}/dns-providers` | Adds a DNS provider; its credentials are sealed and never returned. | `DnsProviderRequest` |
| `DELETE /tenants/{tenant}/dns-providers/{id}` | Deletes a DNS provider; rejected while a certificate uses it. |  |
| `POST /tenants/{tenant}/dns-providers/{id}/records` | Creates a record of any managed type (ADR-0115) at a name the tenant owns. A pending intent is persisted before the provider call, and a marker in the provider record makes retries safe. Record-set types (TXT, MX, SRV, CAA, NS) may join other values at the name; a value that exists unowned, a CNAME at the name or a second TXT policy record (`v=spf1`, …) is `409`. | `DnsRecordPreviewRequest` |
| `POST /tenants/{tenant}/dns-providers/{id}/records/preview` |  | `DnsRecordPreviewRequest` |
| `GET /tenants/{tenant}/managed-dns-records` | Lists only records created or reserved by opngw, not arbitrary provider-zone contents. |  |
| `GET /tenants/{tenant}/managed-dns-records/drift` | Read-only drift check comparing all opngw-owned DNS records against live Cloudflare records and the latest deployed revision. Never mutates DNS or exposes external values. |  |
| `POST /tenants/{tenant}/managed-dns-records/reconcile` | Explicitly reconciles opngw-owned DNS records with the latest deployed revision. Detects externally modified records before any provider mutation and records an audit summary. | `ManagedDnsReconcileRequest` |
| `DELETE /tenants/{tenant}/managed-dns-records/{id}` | Deletes only the provider record whose ID, marker and old value match the stored ownership. |  |
| `PUT /tenants/{tenant}/managed-dns-records/{id}` | Changes only a record previously created by opngw. The name and kind are immutable. | `DnsRecordPreviewRequest` |
| `GET /tenants/{tenant}/public-certificates` | Public certificates of a tenant. |  |
| `POST /tenants/{tenant}/public-certificates` | Requests a certificate from the ACME CA; it is ordered in the background and distributed to all gateways once issued. | `PublicCertificateRequest` |
| `DELETE /tenants/{tenant}/public-certificates/{id}` | Deletes a certificate; gateways fall back to their default certificate for its hosts. |  |

## analytics_engine

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /tenants/{tenant}/analytics_engine/datasets` | The tenant's Analytics Engine datasets, by name, with the bindings that write them. |  |
| `POST /tenants/{tenant}/analytics_engine/sql` | Runs a query of Analytics Engine's SQL (the body, plain text) over the tenant's datasets. Answers `FORMAT JSON` (default), `JSONEachRow` or `TabSeparated`; errors as plain text. |  |

## apis

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /tenants/{tenant}/apis/discovery` | Lists discovered API endpoints and learned request metadata across connected gateways (M11). |  |
| `GET /tenants/{tenant}/apis/discovery/schema` | Exports discovered API endpoints and learned schemas as an OpenAPI 3.1.0 JSON document (M11). |  |

## applications

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /tenants/{tenant}/applications` | Applications of the tenant. |  |
| `POST /tenants/{tenant}/applications` | Creates an application from a starter or an imported manifest. | `ApplicationInput` |
| `POST /tenants/{tenant}/applications/detect` | Suggests a framework preset for a GitHub repository directory (ADR-0101): a checked-in `opngw.yaml` wins; else `package.json`, `go.mod`, `requirements.txt`, `pyproject.toml` and `index.html` decide, and a starter manifest with the preset is returned. | `DetectInput` |
| `POST /tenants/{tenant}/applications/import` | Creates an application from a GitHub repository: reads its `opngw.yaml` and connects the repository for builds. | `SourceInput` |
| `POST /tenants/{tenant}/applications/translate` | Translates a Workers project's Wrangler configuration into an `opngw.yaml` without storing anything (ADR-0122 §2): the answer is 200 also when the translation has errors. | `TranslateInput` |
| `POST /tenants/{tenant}/applications/validate` | Checks a manifest without storing it. | `ManifestInput` |
| `DELETE /tenants/{tenant}/applications/{id}` | Deletes an application. |  |
| `GET /tenants/{tenant}/applications/{id}` | An application with its manifest. |  |
| `PUT /tenants/{tenant}/applications/{id}` | Replaces the manifest; the name follows it. | `ManifestInput` |
| `GET /tenants/{tenant}/applications/{id}/apis` | The developer-portal listing of an application: every `api` component with an `openapi:` document, its version and URLs per environment and its newest versions (ADR-0082 addendum). |  |
| `GET /tenants/{tenant}/applications/{id}/apis/versions` | Versions of an application's APIs, newest deployment first, a page at a time; one environment's or component's with `environment` and `component`. |  |
| `GET /tenants/{tenant}/applications/{id}/deployments` | Deployments of an application, newest first, optionally of one environment and in one status; `total` counts the matching ones. An unknown status answers 422 `invalid_status`, an environment that is neither in the manifest nor has deployments 422 `unknown_environment`. |  |
| `POST /tenants/{tenant}/applications/{id}/deployments` | Deploys the manifest to an environment: read again from the connected repository at the commit its branch points at now, which the OpenAPI documents and builds read too. | `DeployInput` |
| `GET /tenants/{tenant}/applications/{id}/deployments/{deployment}` | One deployment with the state of its containers; an isolate whose host stopped while serving and was started again carries `restart` (`at`, `reason` `memory`, `crashed` or `stalled`, `count`) until a new generation replaces it (ADR-0086 addendum 2026-12-08). |  |
| `POST /tenants/{tenant}/applications/{id}/deployments/{deployment}/dns-sync` | Publishes a deployment's hosts in DNS again (ADR-0168 §3) and answers its DNS status: only the environment's live deployment, and only with a DNS binding (or records left to withdraw). |  |
| `GET /tenants/{tenant}/applications/{id}/deployments/{deployment}/events` | Follows a deployment as server-sent events: `event: deployment` with the deployment, its containers and its builds (status and the end of each build's output) whenever something changes, and `event: build_output` ([`BuildOutputEvent`]) with the output of running builds as it arrives (from runners that send it), until the deployment is finished (succeeded, failed or superseded) or 30 minutes passed. |  |
| `POST /tenants/{tenant}/applications/{id}/deployments/{deployment}/redeploy` | Deploys an earlier deployment again (redeploy, rollback). By default it is a true rollback: the earlier deployment's images, manifest, OpenAPI documents and commit, nothing read from the repository (ADR-0054 addendum 2026-12-08). Database schemas, data, secrets and variables are not rolled back. With `"source": "current"` the earlier images go out with the current `opngw.yaml` instead. | `RedeployInput` |
| `GET /tenants/{tenant}/applications/{id}/environments` | The application's environments: those of the manifest and one per open pull request, with their addresses, newest deployment and the runner that holds their Durable Objects. |  |
| `PATCH /tenants/{tenant}/applications/{id}/environments/{environment}` | Changes an environment's settings: its deployment DNS binding (ADR-0168 §3). Setting one publishes the live deployment's hosts, removing one withdraws the records opngw wrote for it; both run in the background and show in the deployment's DNS status. | `EnvironmentPatch` |
| `DELETE /tenants/{tenant}/applications/{id}/environments/{environment}/bindings/v1/{rest}` | Relays one call of the bindings RPC (`/v1/{rest}` with its query) to the environment's bindings proxy; needs the deploy permission, audited `application.binding_call`. |  |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/bindings/v1/{rest}` | Relays one call of the bindings RPC (`/v1/{rest}` with its query) to the environment's bindings proxy; needs the deploy permission, audited `application.binding_call`. |  |
| `HEAD /tenants/{tenant}/applications/{id}/environments/{environment}/bindings/v1/{rest}` | Relays one call of the bindings RPC (`/v1/{rest}` with its query) to the environment's bindings proxy; needs the deploy permission, audited `application.binding_call`. |  |
| `PATCH /tenants/{tenant}/applications/{id}/environments/{environment}/bindings/v1/{rest}` | Relays one call of the bindings RPC (`/v1/{rest}` with its query) to the environment's bindings proxy; needs the deploy permission, audited `application.binding_call`. |  |
| `POST /tenants/{tenant}/applications/{id}/environments/{environment}/bindings/v1/{rest}` | Relays one call of the bindings RPC (`/v1/{rest}` with its query) to the environment's bindings proxy; needs the deploy permission, audited `application.binding_call`. |  |
| `PUT /tenants/{tenant}/applications/{id}/environments/{environment}/bindings/v1/{rest}` | Relays one call of the bindings RPC (`/v1/{rest}` with its query) to the environment's bindings proxy; needs the deploy permission, audited `application.binding_call`. |  |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/changes` | The change streams of an environment's live deployment with their state. |  |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/changes/{resource}/events` | Events still in a stream's source, oldest first, a page at a time; reading consumes nothing. |  |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/changes/{resource}/webhooks/{webhook}/deliveries` | Batches of a database webhook, newest first, a page at a time (the 100 newest are kept). |  |
| `POST /tenants/{tenant}/applications/{id}/environments/{environment}/changes/{resource}/webhooks/{webhook}/retry` | Lets a failing database webhook try again at the next pass instead of after its backoff. |  |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/cron` | The cron triggers of an environment's live version, with the next time each fires and its newest fire. |  |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/dispatch` | The dispatch namespaces of an environment. |  |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/dispatch/{namespace}/scripts` | The user Workers of a dispatch namespace, by name. |  |
| `DELETE /tenants/{tenant}/applications/{id}/environments/{environment}/dispatch/{namespace}/scripts/{script}` | Deletes a user Worker of a dispatch namespace. |  |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/dispatch/{namespace}/scripts/{script}` | A user Worker of a dispatch namespace. |  |
| `PUT /tenants/{tenant}/applications/{id}/environments/{environment}/dispatch/{namespace}/scripts/{script}` | Uploads a user Worker into a dispatch namespace (Cloudflare's script upload: a `metadata` part with `main_module`, `compatibility_date`, `compatibility_flags`, `bindings` and `tags`, and one part per module); the dispatch Worker runs the new version from its next call. |  |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/kv` | The KV namespaces of an environment's live version. |  |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/kv/{name}/keys` | Keys of a KV namespace by prefix, in the order of their bytes. |  |
| `DELETE /tenants/{tenant}/applications/{id}/environments/{environment}/kv/{name}/values/{key}` | Deletes a key of a KV namespace. |  |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/kv/{name}/values/{key}` | A value of a KV namespace with its metadata. |  |
| `PUT /tenants/{tenant}/applications/{id}/environments/{environment}/kv/{name}/values/{key}` | Stores a value in a KV namespace. | `ValueInput` |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/objects` | Where an environment's Durable Objects are and how their backups stand (ADR-0092); 404 when the environment never had Durable Objects. |  |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/objects/backups` | Backups of an environment's Durable Objects, newest first (kept seven days, the two newest always). |  |
| `POST /tenants/{tenant}/applications/{id}/environments/{environment}/objects/backups` | Backs up an environment's Durable Objects now (ADR-0092): the runner takes the request within 15 seconds and writes a backup that lists its id in `request` (files of objects unchanged since an earlier backup are shared, not uploaded again). |  |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/objects/hosts` | The object hosts of an environment (ADR-0121 §16): workerd's for its isolate classes and a class host per container component with classes; empty before the runner reported one. |  |
| `POST /tenants/{tenant}/applications/{id}/environments/{environment}/objects/restore` | Restores an environment's Durable Objects from a backup (ADR-0092), in place or, when the runner that held them is gone, onto another runner: the request is recorded (and the environment pinned to the new runner), and the latest deployment is rolled out again. The runner stops the object host, puts the backup in place and starts it. Every change after the backup is lost. | `ObjectRestoreInput` |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/openapi/{component}` | The OpenAPI document of an `api` component as its environment runs it, or of one of its versions (ADR-0082). |  |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/queues` | The queues of an environment's live version with their state. |  |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/queues/{name}` | A queue of an environment's live version with its state. |  |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/queues/{name}/deliveries` | Deliveries of a queue, newest first, a page at a time. |  |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/queues/{name}/messages` | Messages of a queue in the order they were sent, without leasing them, a page at a time. |  |
| `POST /tenants/{tenant}/applications/{id}/environments/{environment}/queues/{name}/messages` | Sends a message to a queue. | `MessageInput` |
| `POST /tenants/{tenant}/applications/{id}/environments/{environment}/queues/{name}/purge` | Deletes every message of a queue. |  |
| `POST /tenants/{tenant}/applications/{id}/environments/{environment}/queues/{name}/redrive` | Moves messages from a queue's dead-letter queue back to the queue, visible at once with their attempts reset; messages in flight stay. | `RedriveInput` |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/realtime/changes` | The environment's realtime public key (created on first read), its token version and the limits of realtime changes (ADR-0170 §7). |  |
| `POST /tenants/{tenant}/applications/{id}/environments/{environment}/realtime/changes/apply` | Applies realtime changes at once (ADR-0170 §6): restarts the database instances whose stream enables `changes.realtime` in the environment's live deployment briefly with the realtime role, instead of at the next deployment. It deploys the live deployment again (its manifest, images and OpenAPI documents, previews included), so changes of `opngw.yaml` or of the repository that are not deployed stay so and only instances whose shape differs restart. Nothing restarts when every such instance runs with realtime already. A live deployment without realtime is `409 realtime_not_enabled` (deploy first); a runner without the capability `query-claims` refuses it (`409 runner_outdated`). |  |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/realtime/changes/connections` | The open realtime connections of an environment on this control plane, oldest first, a page at a time. |  |
| `DELETE /tenants/{tenant}/applications/{id}/environments/{environment}/realtime/changes/connections/{connection}` | Closes an open realtime connection of the environment (`system kicked`, then the socket). The client may connect again; revoke its tokens to keep it out. |  |
| `POST /tenants/{tenant}/applications/{id}/environments/{environment}/realtime/changes/key` | Rotates the environment's realtime public key: new connections need the new one, open connections with the old one are closed (at once in this process, at their next check otherwise). Changes tokens stay valid; revoke them separately. |  |
| `POST /tenants/{tenant}/applications/{id}/environments/{environment}/realtime/changes/tokens` | Issues a changes token for the environment (ADR-0170 §1), as the `realtime` binding's `createChangesToken` does for the application's backend: for tools and debugging. The claims are those the subscriber's checks run with. | `ChangesTokenInput` |
| `POST /tenants/{tenant}/applications/{id}/environments/{environment}/realtime/changes/tokens/revoke` | Revokes every changes token of the environment issued so far (raises its token version); connections with one are closed (at once in this process, at their next check otherwise). |  |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/workflows/{workflow}/instances` | Instances of a workflow, newest first. |  |
| `POST /tenants/{tenant}/applications/{id}/environments/{environment}/workflows/{workflow}/instances` | Starts an instance of a workflow (`workflow.api: true`) in an environment's live version. | `InstanceInput` |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/workflows/{workflow}/instances/{instance}` | One instance with its steps. |  |
| `POST /tenants/{tenant}/applications/{id}/environments/{environment}/workflows/{workflow}/instances/{instance}/events` | Sends an event to an instance; a step waiting for its type continues with the payload. | `EventInput` |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/workflows/{workflow}/instances/{instance}/history` | What happened to an instance, oldest first, a page at a time (the newest 2000 entries are kept). |  |
| `POST /tenants/{tenant}/applications/{id}/environments/{environment}/workflows/{workflow}/instances/{instance}/pause` | Pauses an instance: the engine does not call it until it is resumed; a call in flight finishes first (`state` is `waitingForPause` meanwhile). |  |
| `POST /tenants/{tenant}/applications/{id}/environments/{environment}/workflows/{workflow}/instances/{instance}/restart` | Starts an instance again from its first step with its params (also after it ended); its steps and events are dropped. Refused with `409 busy` while a call holds it. |  |
| `POST /tenants/{tenant}/applications/{id}/environments/{environment}/workflows/{workflow}/instances/{instance}/resume` | Resumes a paused instance; a sleep or retry whose time has passed runs at once. |  |
| `POST /tenants/{tenant}/applications/{id}/environments/{environment}/workflows/{workflow}/instances/{instance}/retry` | Runs an errored instance again from where it failed: its finished steps are kept, the steps that failed for good after the last finished one run again with fresh attempts (ADR-0087 addendum). `409 not_errored` for any other status. |  |
| `POST /tenants/{tenant}/applications/{id}/environments/{environment}/workflows/{workflow}/instances/{instance}/terminate` | Ends an instance that has not ended; a call in flight finishes but changes nothing. |  |
| `GET /tenants/{tenant}/applications/{id}/github-trust` | The application's trust rules for GitHub Actions. |  |
| `POST /tenants/{tenant}/applications/{id}/github-trust` | Trusts GitHub ID tokens whose `sub` matches the pattern: they are exchanged for deploy tokens that act as the caller, limited to this application. | `TrustInput` |
| `DELETE /tenants/{tenant}/applications/{id}/github-trust/{rule}` | Removes a trust rule; its deploy tokens stop working at once. |  |
| `GET /tenants/{tenant}/applications/{id}/inputs` | Secrets and variables an environment needs: generated, computed and those to provide. |  |
| `GET /tenants/{tenant}/applications/{id}/logs` | Recent output of a component's running containers, read from the runner on request (logs are not stored by the control plane). Needs `config:deploy`: output may contain personal data. |  |
| `GET /tenants/{tenant}/applications/{id}/logs/stream` | Follows a component's output live as server-sent events (`event: line`, JSON [`StreamLine`]): the last 100 lines first, then new ones every two seconds, for at most 30 minutes. An `event: error` with a message ends the stream when the runner can't be reached. Needs `config:deploy` like the logs. |  |
| `GET /tenants/{tenant}/applications/{id}/metrics` | Health of an environment's live version: containers per component as the runner reports them, scale to zero with its cold starts, and the requests the gateways counted in a range (ADR-0158). |  |
| `POST /tenants/{tenant}/applications/{id}/postgres/{environment}/{resource}/restore` | Restores an environment's PostgreSQL resource to a point in time (ADR-0070): the request is recorded and the environment's latest deployment is rolled out again; the runner stops the instance, rebuilds its data from the backups, and the instance recovers to that time. Every change after it is lost. | `PostgresRestoreInput` |
| `DELETE /tenants/{tenant}/applications/{id}/previews/{number}` | Removes the preview of a pull request by hand (it also goes when the pull request closes). |  |
| `PUT /tenants/{tenant}/applications/{id}/previews/{number}` | Opens or updates the preview `number` by hand, without a pull request: what the GitHub App does for an opened pull request, with the application's stored manifest (ADR-0120). Its database branches are made from the base environment at the first call. | `PreviewOpenInput` |
| `GET /tenants/{tenant}/applications/{id}/replicas` | Replicas per environment and component: from the manifest and set without a commit. |  |
| `PUT /tenants/{tenant}/applications/{id}/replicas` | Sets the replicas of a component in an environment without a commit (ADR-0082). The live version changes right away; later deployments keep the override until it is removed. | `ReplicasInput` |
| `GET /tenants/{tenant}/applications/{id}/scale` | Environments of an application that scale to zero, with their state. |  |
| `GET /tenants/{tenant}/applications/{id}/secrets` | Secrets of an application (names only). |  |
| `DELETE /tenants/{tenant}/applications/{id}/secrets/{environment}/{name}` | Deletes a secret. |  |
| `PUT /tenants/{tenant}/applications/{id}/secrets/{environment}/{name}` | Sets a secret value of one environment; containers that use it are replaced on the next deployment. | `SecretInput` |
| `PUT /tenants/{tenant}/applications/{id}/sign-in/{environment}/{resource}` | Chooses the user directory (and optionally an existing client) of a sign-in resource; the next deployment uses them (ADR-0076). | `SignInInput` |
| `DELETE /tenants/{tenant}/applications/{id}/source` | Disconnects the repository. |  |
| `GET /tenants/{tenant}/applications/{id}/source` | The repository an application is built from. |  |
| `PUT /tenants/{tenant}/applications/{id}/source` | Connects (or changes) the repository an application is built from. | `SourceInput` |
| `GET /tenants/{tenant}/applications/{id}/triggers` | Fires of the application's cron triggers, newest first (the 100 newest per trigger are kept). |  |
| `DELETE /tenants/{tenant}/applications/{id}/variables/{environment}/{name}` | Removes a variable value (its default applies again). |  |
| `PUT /tenants/{tenant}/applications/{id}/variables/{environment}/{name}` | Sets a variable of one environment. | `VariableInput` |
| `GET /tenants/{tenant}/container-registries` | The tenant's external container registries. |  |
| `POST /tenants/{tenant}/container-registries` | Adds an external container registry. | `CreateContainerRegistry` |
| `DELETE /tenants/{tenant}/container-registries/{id}` | Deletes an external container registry; deployments that name it fail to build or pull. |  |
| `PUT /tenants/{tenant}/container-registries/{id}` | Replaces host, login and password of an external container registry. | `UpdateContainerRegistry` |
| `GET /tenants/{tenant}/github` | GitHub in a tenant: whether the app exists and the installations the caller can use here. |  |
| `GET /tenants/{tenant}/github/repositories` | Repositories for the repository picker: those of the organization's installations and of the caller's own, each tagged with its source. |  |
| `GET /tenants/{tenant}/grants` | The tenant's management grants, newest request first. |  |
| `DELETE /tenants/{tenant}/grants/{id}` | Revokes the grant and its token; the environment's next deployment asks again. |  |
| `GET /tenants/{tenant}/grants/{id}` | One grant. |  |
| `POST /tenants/{tenant}/grants/{id}/approve` | Approves the pending request: the grant takes its scopes and directory, and the deployment that waited on it starts. |  |
| `POST /tenants/{tenant}/grants/{id}/deny` | Denies the pending request; an earlier approval stays, and the next deployment asks again. |  |
| `POST /tenants/{tenant}/grants/{id}/rotate` | Issues a new token (the previous one works for ten more minutes) and redeploys the environment so its components get it. |  |
| `GET /tenants/{tenant}/managed-routes` | Routes of the tenant's live applications, as the gateway serves them. |  |

## billing

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /tenants/{tenant}/billing` | Usage of the tenant and its organization in the current period; with billing on also plan, quotas, dunning state and payment method. |  |
| `GET /tenants/{tenant}/billing/usage` | Usage totals of the tenant per period, newest first. |  |

## browser

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/browser/egress` | Private networks the environment's browsers may reach (ADR-0130 addendum E1; readable with the configuration permission). Without any, they reach public addresses only. |  |
| `PUT /tenants/{tenant}/applications/{id}/environments/{environment}/browser/egress` | Opens private networks to the environment's browsers (operators of the installation: the networks are theirs). Loopback, the runner's own and the control plane's addresses stay refused. Runners apply it with the next binding set. | `BrowserEgress` |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/browser/sessions` | Sessions of the environment's `browser` bindings with their targets (in the order they were opened), the history and the tenant's limits (readable with the configuration permission). |  |
| `DELETE /tenants/{tenant}/applications/{id}/environments/{environment}/browser/sessions/{session}` | Closes a session (`NormalClosure`); needs the deploy permission, audited `browser.session.close`. |  |
| `GET /tenants/{tenant}/applications/{id}/environments/{environment}/browser/sessions/{session}/live` | Live View of a session over a WebSocket with the user's session cookie or a bearer token; `view` needs the configuration permission, `interactive` the deploy permission and is audited `browser.live_view.interactive`. |  |
| `POST /tenants/{tenant}/applications/{id}/environments/{environment}/browser/sessions/{session}/live_url` | Signs a Live View URL of a session for the signed-in user. | `LiveUrlInput` |
| `GET /tenants/{tenant}/browser/limits` | The tenant's browser limits (readable with the configuration permission). |  |
| `PUT /tenants/{tenant}/browser/limits` | Sets the tenant's browser limits (operators of the installation: the browsers run on its runners). Runners apply them with the next binding set. | `BrowserLimits` |

## configuration

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /tenants/{tenant}/api-keys` | API keys of a tenant (without secrets). |  |
| `POST /tenants/{tenant}/api-keys` | Creates an API key; it is active on all gateways immediately (no deployment needed). | `ApiKeyInput` |
| `DELETE /tenants/{tenant}/api-keys/{id}` | Revokes an API key on all gateways immediately. |  |
| `POST /tenants/{tenant}/api-keys/{id}/rotate` | Rotates an API key: issues a new key with the same scopes; the old one expires after the overlap. | `RotateInput` |
| `GET /tenants/{tenant}/apis` | APIs of a tenant. |  |
| `POST /tenants/{tenant}/apis` | Creates an API. | `ApiInput` |
| `POST /tenants/{tenant}/apis/import` | Imports an OpenAPI document: API, version, validation schema and route (draft). Importing the same document again replaces the document and keeps the route. | `ImportInput` |
| `DELETE /tenants/{tenant}/apis/{id}` | Deletes an API and its routes. |  |
| `DELETE /tenants/{tenant}/apis/{id}/schema` | Removes the OpenAPI document of an API (draft). |  |
| `PUT /tenants/{tenant}/apis/{id}/schema` | Sets the OpenAPI document of an API and its validation mode (draft; live after a deployment). | `ApiSchema` |
| `GET /tenants/{tenant}/apis/{id}/usage` | Requests per version and caller over the last days, to plan the retirement of old versions. |  |
| `POST /tenants/{tenant}/apis/{id}/versions` | Adds a version to an API. | `VersionInput` |
| `DELETE /tenants/{tenant}/apis/{id}/versions/{name}` | Removes a version that no route uses. |  |
| `PUT /tenants/{tenant}/apis/{id}/versions/{name}` | Changes the lifecycle of a version. | `VersionUpdate` |
| `DELETE /tenants/{tenant}/apis/{id}/versions/{name}/schema` | Removes the OpenAPI document of a version; its routes use the API's document again (draft). |  |
| `PUT /tenants/{tenant}/apis/{id}/versions/{name}/schema` | Sets the OpenAPI document of a version; its routes are validated against it instead of the API's document (draft). | `ApiSchema` |
| `POST /tenants/{tenant}/cache/purge` | Purges cached responses of a tenant across all connected edge (L1) and gateway (L2) nodes. | `CachePurgeInput` |
| `GET /tenants/{tenant}/changes` | Undeployed changes of the draft compared with the newest deployment. |  |
| `POST /tenants/{tenant}/changes/discard` | Resets the draft (APIs, pools, routes) to the newest deployment. |  |
| `GET /tenants/{tenant}/config` | The draft as a declarative document (names instead of ids, no secrets). |  |
| `PUT /tenants/{tenant}/config` | Replaces the parts of the draft a declarative document describes; deploy afterwards. | `ConfigDocument` |
| `GET /tenants/{tenant}/deployments` | Deployed revisions of a tenant, newest first. |  |
| `POST /tenants/{tenant}/deployments` | Deploys the current draft (validated, conflict-checked against other tenants, signed, pushed). |  |
| `POST /tenants/{tenant}/deployments/{revision}/rollback` | Deploys an earlier revision again (rollback); the draft stays unchanged. |  |
| `GET /tenants/{tenant}/directories` | Directories of a tenant. |  |
| `POST /tenants/{tenant}/directories` | Creates a directory (effective on all gateways immediately). | `DirectoryInput` |
| `DELETE /tenants/{tenant}/directories/{id}` | Deletes an unused directory. |  |
| `PUT /tenants/{tenant}/directories/{id}` | Replaces a directory. | `DirectoryInput` |
| `GET /tenants/{tenant}/dns/zones` | Lists authoritative DNS zones (with records and public `DNSSEC` DS metadata) of a tenant. |  |
| `POST /tenants/{tenant}/dns/zones` | Creates an authoritative DNS zone (optionally generating a `DNSSEC` `ECDSAP256SHA256` CSK) and publishes it to gateways/edges. | `CreateZoneInput` |
| `DELETE /tenants/{tenant}/dns/zones/{id}` | Deletes an authoritative DNS zone and all its records, then republishes snapshots. |  |
| `GET /tenants/{tenant}/dns/zones/{id}` | Gets a single authoritative DNS zone of a tenant. |  |
| `POST /tenants/{tenant}/dns/zones/{id}/records` | Adds a DNS record set to an authoritative zone and republishes snapshots. | `DnsRecordInput` |
| `DELETE /tenants/{tenant}/dns/zones/{id}/records/{record_id}` | Deletes a DNS record set from an authoritative zone and republishes snapshots. |  |
| `PUT /tenants/{tenant}/dns/zones/{id}/records/{record_id}` | Updates an existing DNS record set in an authoritative zone and republishes snapshots. | `DnsRecordInput` |
| `GET /tenants/{tenant}/pools` | Pools of a tenant. |  |
| `POST /tenants/{tenant}/pools` | Creates a pool. | `PoolInput` |
| `DELETE /tenants/{tenant}/pools/{id}` | Deletes an unused pool. |  |
| `PUT /tenants/{tenant}/pools/{id}` | Replaces a pool. | `PoolInput` |
| `GET /tenants/{tenant}/portal` | Reads the self-hosted developer portal configuration of a tenant. |  |
| `PUT /tenants/{tenant}/portal` | Updates the self-hosted developer portal configuration of a tenant. | `PortalInput` |
| `GET /tenants/{tenant}/portal/apis/{id}/openapi.json` | Returns an API's (or version's) `OpenAPI` JSON specification from the developer portal. |  |
| `GET /tenants/{tenant}/portal/catalog` | Returns the developer portal API catalog for authenticated tenant members. |  |
| `GET /tenants/{tenant}/portal/keys` | Lists the caller's own self-service API keys in this tenant. |  |
| `POST /tenants/{tenant}/portal/keys` | Creates a scoped self-service API key owned by the signed-in developer. | `PortalKeyInput` |
| `DELETE /tenants/{tenant}/portal/keys/{id}` | Revokes one of the caller's own self-service API keys. |  |
| `GET /tenants/{tenant}/rollout` | Which nodes run the tenant's newest revision. |  |
| `GET /tenants/{tenant}/routes` | Routes of a tenant (draft). |  |
| `POST /tenants/{tenant}/routes` | Creates a route. | `RouteInput` |
| `DELETE /tenants/{tenant}/routes/{id}` | Deletes a route. |  |
| `PUT /tenants/{tenant}/routes/{id}` | Replaces a route. | `RouteInput` |
| `PUT /tenants/{tenant}/routes/{id}/crs` | Sets or clears the anomaly scoring rules of a draft route. |  |

## databases

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /tenants/{tenant}/databases` | The tenant's databases. |  |
| `POST /tenants/{tenant}/databases` | Creates a database. | `DatabaseInput` |
| `GET /tenants/{tenant}/databases/regions` | The regions of the approved database nodes: what a database's `primary_region` and replica `regions` may name (`GET /regions` lists the gateways' regions instead). |  |
| `DELETE /tenants/{tenant}/databases/{id}` | Removes a database; database nodes delete its file. |  |
| `GET /tenants/{tenant}/databases/{id}` | One database. |  |
| `PATCH /tenants/{tenant}/databases/{id}` | Changes a database: its read replication (ADR-0125). | `DatabaseUpdate` |
| `GET /tenants/{tenant}/databases/{id}/advisors` | The advisors of a SQLite database: foreign keys without an index and duplicate indexes (SQLite keeps no index statistics and has no row level security). |  |
| `GET /tenants/{tenant}/databases/{id}/branches` | The manual branches of an application's SQLite database. |  |
| `POST /tenants/{tenant}/databases/{id}/branches` | Creates a manual branch of an application's SQLite database: a new database linked to the environment `branch-<name>`, copied by the database node (`copy`), given the base's schema and migration history (`schema`, default) or empty. It is ready within seconds; `GET` shows its status. | `ManualBranchInput` |
| `DELETE /tenants/{tenant}/databases/{id}/branches/{name}` | Removes a manual branch of a SQLite database with its database (the node deletes the file and its backups). |  |
| `POST /tenants/{tenant}/databases/{id}/editor/indexes` | Creates an index on a SQLite table (`unique`, partial with `where`). | `IndexInput` |
| `DELETE /tenants/{tenant}/databases/{id}/editor/indexes/{schema}/{name}` | Drops an index of a SQLite database (schema `main`). |  |
| `POST /tenants/{tenant}/databases/{id}/editor/query` | Runs one statement on a SQLite database: read-only unless `write` (refused with `403 read_only` when it would write). | `QueryInput` |
| `GET /tenants/{tenant}/databases/{id}/editor/schema` | The structure of a SQLite database (`main`): tables and views with columns, indexes (partial predicates from their statements) and foreign keys. SQLite has no row level security. |  |
| `GET /tenants/{tenant}/databases/{id}/editor/schemas` | The schemas of a SQLite database: `main`. |  |
| `GET /tenants/{tenant}/databases/{id}/editor/tables` | Tables and views of a SQLite database. |  |
| `GET /tenants/{tenant}/databases/{id}/editor/tables/{schema}/{table}` | A SQLite table with its columns. |  |
| `GET /tenants/{tenant}/databases/{id}/editor/tables/{schema}/{table}/rows` | A page of a SQLite table's rows, ordered by its primary key (or row id), with the columns' declared types. |  |
| `GET /tenants/{tenant}/databases/{id}/replicas` | Where a database lives: its primary and replicas with their regions and lag (ADR-0125 addendum), read from each node. |  |
| `POST /tenants/{tenant}/databases/{id}/restore` | Restores a database to a point in time from its backups; the database node applies it within seconds. Every change after that time is lost (it stays in older backups for a while). | `RestoreInput` |
| `GET /tenants/{tenant}/databases/{id}/tokens` | The tokens of a database (without secrets). |  |
| `POST /tenants/{tenant}/databases/{id}/tokens` | Creates a token; the response holds the secret, which is not shown again. | `TokenInput` |
| `DELETE /tenants/{tenant}/databases/{id}/tokens/{token}` | Revokes a token. |  |
| `GET /tenants/{tenant}/postgres` | The tenant's managed PostgreSQL instances: its standalone databases (first) and one per environment and PostgreSQL resource of its applications. `q` matches the application, environment, resource or database name. |  |
| `POST /tenants/{tenant}/postgres` | Creates a standalone PostgreSQL database: it is placed on the runner with the fewest workloads right away. Applications reach it through a binding (ADR-0083); it has no public address. Backups, point-in-time restore, export and import work as for application databases. | `PostgresCreateInput` |
| `DELETE /tenants/{tenant}/postgres/{instance}` | Removes a standalone database: its runner stops it. The body confirms with its name. Backups stay for their seven days; the data volume stays on the runner. A database that an environment binds cannot be removed (`409 in_use`). | `PostgresDeleteInput` |
| `GET /tenants/{tenant}/postgres/{instance}` | One instance. |  |
| `GET /tenants/{tenant}/postgres/{instance}/advisors` | The advisors of a PostgreSQL instance: row level security of the tables the application role reaches, policies without row level security, foreign keys without an index, unused and duplicate indexes, tables without a primary key. |  |
| `GET /tenants/{tenant}/postgres/{instance}/branches` | The manual branches of an application's PostgreSQL instance. |  |
| `POST /tenants/{tenant}/postgres/{instance}/branches` | Creates a manual branch of an application's PostgreSQL instance: a standalone database named `name` (same major version and grants) on the runner with the fewest workloads, filled from the base by an export and an import job (`schema` by default, `copy` up to 5 GiB, or `empty`); the base's roles exist there for its policies. `GET` shows its status. | `ManualBranchInput` |
| `DELETE /tenants/{tenant}/postgres/{instance}/branches/{name}` | Removes a manual branch of a PostgreSQL instance with its standalone database (its runner stops it; backups stay for their seven days, as for every removed standalone database). A branch an environment binds cannot be removed (`409 in_use`). |  |
| `POST /tenants/{tenant}/postgres/{instance}/connection` | The database, roles and passwords of a standalone database. Audited; needs `config:deploy`. |  |
| `POST /tenants/{tenant}/postgres/{instance}/editor/foreign-keys` | Adds a foreign key (a relation) with its referential actions. | `ForeignKeyInput` |
| `DELETE /tenants/{tenant}/postgres/{instance}/editor/foreign-keys/{schema}/{table}/{name}` | Drops a foreign key. |  |
| `PATCH /tenants/{tenant}/postgres/{instance}/editor/foreign-keys/{schema}/{table}/{name}` | Changes a foreign key: dropped and added with the new definition in one statement. | `ForeignKeyChange` |
| `POST /tenants/{tenant}/postgres/{instance}/editor/indexes` | Creates an index (`unique`, partial with `where`, a `method`). | `IndexInput` |
| `DELETE /tenants/{tenant}/postgres/{instance}/editor/indexes/{schema}/{name}` | Drops an index. |  |
| `PATCH /tenants/{tenant}/postgres/{instance}/editor/indexes/{schema}/{name}` | Renames an index. | `IndexChange` |
| `POST /tenants/{tenant}/postgres/{instance}/editor/policies` | Creates a row level security policy. | `PolicyInput` |
| `DELETE /tenants/{tenant}/postgres/{instance}/editor/policies/{schema}/{table}/{name}` | Drops a policy. |  |
| `PATCH /tenants/{tenant}/postgres/{instance}/editor/policies/{schema}/{table}/{name}` | Changes a policy: its roles, `using`, `with_check` and name. `using` and `with_check` are absent (unchanged), `null` (removed) or an expression (set); a removal reads the policy from the catalog and answers `DROP POLICY` and `CREATE POLICY` (one transaction), since `ALTER POLICY` cannot remove an expression. | `PolicyChange` |
| `POST /tenants/{tenant}/postgres/{instance}/editor/query` | Runs one statement on a PostgreSQL instance: in `BEGIN READ ONLY` and rolled back unless `write` (refused with `403 read_only` when it would write, as on SQLite); as the application role unless `role: owner` (never the superuser). | `QueryInput` |
| `GET /tenants/{tenant}/postgres/{instance}/editor/schema` | The structure of a PostgreSQL schema (`public` by default): tables and views with columns, indexes, foreign keys, row level security and policies, read from the catalog in one read-only statement as the owner role; with the instance's roles for policies. |  |
| `GET /tenants/{tenant}/postgres/{instance}/editor/schemas` | The schemas of a PostgreSQL instance (system schemas left out). |  |
| `GET /tenants/{tenant}/postgres/{instance}/editor/tables` | Tables, views and materialized, foreign and partitioned tables of a PostgreSQL schema (`public` without `schema`). |  |
| `GET /tenants/{tenant}/postgres/{instance}/editor/tables/{schema}/{table}` | A PostgreSQL table with its columns. |  |
| `PUT /tenants/{tenant}/postgres/{instance}/editor/tables/{schema}/{table}/row-security` | Turns row level security of a table on or off, and `FORCE` for its owner. | `RowSecurityInput` |
| `GET /tenants/{tenant}/postgres/{instance}/editor/tables/{schema}/{table}/rows` | A page of a PostgreSQL table's rows, ordered by its primary key (or physical position), with the columns' declared types. |  |
| `POST /tenants/{tenant}/postgres/{instance}/exports` | Exports the database in `pg_dump`'s custom format without interrupting it. The export runs on the instance's runner; poll the job and download the file within seven days. Gives all data away, so it needs `config:deploy` like a restore. |  |
| `GET /tenants/{tenant}/postgres/{instance}/exports/{job}/download` | Downloads a finished export (`application/octet-stream`, `pg_restore` reads it), named `<application>-<environment>-<resource>-<time>.dump`. Audited. |  |
| `POST /tenants/{tenant}/postgres/{instance}/imports` | Replaces the database with a dump: the body is the file, raw (`application/octet-stream`, at most 10 GiB), either `pg_dump -Fc` (custom format) or plain SQL. It is stored first; the import then runs on the instance's runner as the owner role into a new database that replaces the old one only if it succeeded. The state before stays reachable through a point-in-time restore. |  |
| `GET /tenants/{tenant}/postgres/{instance}/jobs` | Exports and imports of an instance, newest first. |  |
| `GET /tenants/{tenant}/postgres/{instance}/jobs/{job}` | One export or import (poll it until it is `succeeded` or `failed`). |  |
| `GET /tenants/{tenant}/postgres/{instance}/query-logs` | The query log of a PostgreSQL instance: statements whose mean time within a five-minute window reached 100 ms, sampled from `pg_stat_statements` and kept seven days. |  |
| `GET /tenants/{tenant}/postgres/{instance}/query-stats` | The statements a PostgreSQL instance spent its time on, from `pg_stat_statements`: calls, total, mean and longest time and rows of the owner's and the application role's statements. |  |
| `POST /tenants/{tenant}/postgres/{instance}/restore` | Restores a standalone database to a point in time (ADR-0070): the runner stops it, rebuilds its data from the backups and starts it again. Every change after that time is lost. | `PostgresStandaloneRestoreInput` |
| `GET /tenants/{tenant}/postgres/{instance}/upgrades` | The images of an instance and its upgrades. |  |
| `POST /tenants/{tenant}/postgres/{instance}/upgrades` | Plans an upgrade to the configured image of the instance's major version: an export first, then the new image on the same volume; if it does not come up, the old image runs again. | `PostgresUpgradeInput` |
| `DELETE /tenants/{tenant}/postgres/{instance}/upgrades/{upgrade}` | Cancels a planned upgrade that has not started. |  |

## email

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /tenants/{tenant}/email/domains` | The tenant's sending domains. |  |
| `POST /tenants/{tenant}/email/domains` | Adds a sending domain: generates its DKIM key (sealed in the vault) and returns the DNS plan. Sending from it starts once `verify` finds the required records. | `EmailDomainInput` |
| `DELETE /tenants/{tenant}/email/domains/{domain}` | Removes a sending domain and its DKIM key; waiting messages from it fail. Its DNS records stay until they are removed at the DNS provider. |  |
| `GET /tenants/{tenant}/email/domains/{domain}` | A sending domain with its DNS plan and the result of the last check. |  |
| `PATCH /tenants/{tenant}/email/domains/{domain}` | Changes the settings of a sending domain (ADR-0117 §7). | `EmailDomainSettings` |
| `POST /tenants/{tenant}/email/domains/{domain}/dns/apply` | Opts the domain into automatic DNS: creates exactly the records the preview shows as `create` (each marked with an operation id stored first, so a retry never makes a second one), tracks their ids, updates tracked records whose planned value changed, and reports conflicts, which it leaves alone. Verifying the domain stays its own step (records need to propagate). | `DnsProviderChoice` |
| `POST /tenants/{tenant}/email/domains/{domain}/dns/preview` | Compares every planned record with the provider's records at its exact name; changes nothing. | `DnsProviderChoice` |
| `POST /tenants/{tenant}/email/domains/{domain}/dns/rollback` | Deletes the records automatic DNS created, each only after re-checking its zone, marker and content; a record changed outside opngw stays (reported, still tracked). With nothing left tracked the domain is back to manual DNS. |  |
| `POST /tenants/{tenant}/email/domains/{domain}/verify` | Looks up every record of the DNS plan. The domain sends while every required record (DKIM and the return path's SPF) is found; a failed check stops sending until the records are back. |  |
| `GET /tenants/{tenant}/email/events` | The tenant's delivery events, newest first. |  |
| `GET /tenants/{tenant}/email/keys` | The tenant's sending keys (without secrets). |  |
| `POST /tenants/{tenant}/email/keys` | Creates a sending key bound to From domains or addresses; the secret is not shown again. | `EmailKeyInput` |
| `DELETE /tenants/{tenant}/email/keys/{id}` | Revokes a sending key. |  |
| `GET /tenants/{tenant}/email/messages` | The tenant's messages, newest first (a sending key sees its own only). |  |
| `POST /tenants/{tenant}/email/messages` | Deprecated (removed in 0.3.0; use `POST …/email/sending/send` and `…/send_raw`, ADR-0117). Sends a message: checks From, recipients and limits, queues it and answers at once (202); the worker signs it with the domain's DKIM key and hands it to the relay. The delivery status is at `GET …/email/messages/{id}`. With an `Idempotency-Key` header, the same request within 24 hours returns the first message (200, `Idempotent-Replayed: true`) instead of sending again. A raw message (`from`, `to`, `raw`) is sent as it is, completed and signed (ADR-0108 §9). | `SendInput` |
| `GET /tenants/{tenant}/email/messages/{id}` | A message's delivery status (a sending key sees its own only). `id` is the message's UUID or its `Message-ID` (`<…@domain>`, Cloudflare's `message_id`). |  |
| `GET /tenants/{tenant}/email/messages/{id}/events` | The events of one message, newest first (a sending key sees its own messages only). |  |
| `GET /tenants/{tenant}/email/metrics` | Sent, delivered, bounced, complained … per day and sending domain, with the bounce and complaint rates. |  |
| `POST /tenants/{tenant}/email/onboarding` | Onboards a domain in one flow: adds it (DKIM key, survey of the zone's mail records, which are kept), applies its DNS plan through the DNS provider (`auto`) or returns it for manual entry, and with `verify` checks it right away. Running it again with the same input is safe: the domain is kept, records opngw created are not created twice, missing ones are retried. | `EmailOnboardingInput` |
| `GET /tenants/{tenant}/email/onboarding/{domain}` | The onboarding of a domain: its steps, its DNS plan and what the last check found. Works for every sending domain, also one added without the flow. |  |
| `POST /tenants/{tenant}/email/onboarding/{domain}/verify` | One verification for sending and routing: checks the DNS plan; a verified domain sends (when its purpose includes sending) and, when its purpose includes routing, gets routing turned on and its MX records checked. Run it again until the status is `active`. |  |
| `POST /tenants/{tenant}/email/sending/send` | Sends an email (Cloudflare's `POST /accounts/{account_id}/email/sending/send`): the structured builder, checked, queued and answered at once; delivery results arrive as events and webhooks. Sending keys (`Bearer opngw_mail_…`) or members with `config:write`. With an `Idempotency-Key` header, the same request within 24 hours answers the first result again. | `SendInput` |
| `POST /tenants/{tenant}/email/sending/send_raw` | Sends a raw MIME email (Cloudflare's `POST …/email/sending/send_raw`): `from` and `recipients` are the envelope; the message is completed (Message-ID, Date) and signed. | `SendRawInput` |
| `GET /tenants/{tenant}/email/sending/suppressions` | The tenant's suppressions, newest first (Cloudflare's list call); expired entries are not listed. |  |
| `POST /tenants/{tenant}/email/sending/suppressions` | Adds a manual suppression (Cloudflare's create call); an existing mutable entry of the same address and scope is replaced. | `SuppressionCreate` |
| `POST /tenants/{tenant}/email/sending/suppressions/bulk` | Imports suppressions (Cloudflare's bulk call): items with the same address and scope are deduplicated, read-only entries are skipped, existing mutable ones replaced; at most 1,000 items and 10 imports per minute. | `SuppressionImport` |
| `DELETE /tenants/{tenant}/email/sending/suppressions/{id}` | Deletes a suppression (Cloudflare's delete call): mail goes to the address again in its scope. |  |
| `GET /tenants/{tenant}/email/sending/suppressions/{id}` | One suppression. |  |
| `PATCH /tenants/{tenant}/email/sending/suppressions/{id}` | Changes the expiry or note of a suppression (Cloudflare's edit call): `expires_at: null` makes it permanent, `note: ""` clears the note; the scope cannot change. |  |
| `GET /tenants/{tenant}/email/suppressions` | Deprecated (removed in 0.3.0; use `GET …/email/sending/suppressions`): the tenant's suppression list, every scope. |  |
| `POST /tenants/{tenant}/email/suppressions` | Deprecated (removed in 0.3.0; use `POST …/email/sending/suppressions`): adds an address to the suppression list (a `manual` `account` entry). | `SuppressionInput` |
| `DELETE /tenants/{tenant}/email/suppressions/{address}` | Deprecated (removed in 0.3.0; use `DELETE …/email/sending/suppressions/{id}`): removes every mutable entry of an address: mail goes to it again. |  |
| `GET /tenants/{tenant}/email/webhooks` | The tenant's webhooks for delivery events. |  |
| `POST /tenants/{tenant}/email/webhooks` | Creates a webhook; the signing secret is not shown again. | `EmailWebhookInput` |
| `DELETE /tenants/{tenant}/email/webhooks/{id}` | Deletes a webhook and its pending deliveries. |  |
| `POST /tenants/{tenant}/email/webhooks/{id}/test` | Sends a signed test event (`type: test`) to a webhook at once. |  |

## email-routing

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /tenants/{tenant}/email/routing/activity` | The activity log of routed mail (kept 30 days). |  |
| `GET /tenants/{tenant}/email/routing/destinations` | The tenant's destination addresses. |  |
| `POST /tenants/{tenant}/email/routing/destinations` | Adds a destination address and sends it a verification mail (through the send queue, from `opngw-verify@` the tenant's first verified routing domain). Mail is forwarded to it only after someone confirmed the link in that mail. | `DestinationInput` |
| `DELETE /tenants/{tenant}/email/routing/destinations/{id}` | Removes a destination address; rules that name it forward to it no longer. |  |
| `POST /tenants/{tenant}/email/routing/destinations/{id}/resend` | Sends a pending destination a new verification mail (at most once a minute); the old link stops working. |  |
| `GET /tenants/{tenant}/email/routing/domains` | The tenant's sending domains with their routing. |  |
| `GET /tenants/{tenant}/email/routing/domains/{domain}` | The routing of one domain. |  |
| `PUT /tenants/{tenant}/email/routing/domains/{domain}` | Turns receiving on or off for a verified sending domain. The domain's MX records decide whether mail arrives; `verify` checks them. | `RoutingDomainInput` |
| `POST /tenants/{tenant}/email/routing/domains/{domain}/verify` | Looks up the domain's MX records: `active` once every planned mail host is there and no other. |  |
| `GET /tenants/{tenant}/email/routing/metrics` | Metrics of routed mail: received, forwarded, dropped, rejected, handled by an application, failed and bounced, per day. |  |
| `GET /tenants/{tenant}/email/routing/rules` | The tenant's rules (of one domain), by domain and address. |  |
| `POST /tenants/{tenant}/email/routing/rules` | Creates a rule: an address or the catch-all of a routing domain, and what happens to its mail. Forward rules name destination addresses of the tenant (mail goes only to confirmed ones); worker rules name a component with `triggers.email: true`. | `RuleInput` |
| `DELETE /tenants/{tenant}/email/routing/rules/{id}` | Removes a rule. |  |
| `GET /tenants/{tenant}/email/routing/rules/{id}` | One rule. |  |
| `PUT /tenants/{tenant}/email/routing/rules/{id}` | Replaces a rule (its domain stays). | `RuleInput` |

## firewall

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /tenants/{tenant}/firewall/lists` | Named lists of a tenant (draft). |  |
| `POST /tenants/{tenant}/firewall/lists` | Adds a list to the draft. | `ListInput` |
| `DELETE /tenants/{tenant}/firewall/lists/{id}` | Deletes a list; rejected while a rule uses it. |  |
| `PUT /tenants/{tenant}/firewall/lists/{id}` | Replaces a list; rejected if a rule would no longer compile (e.g. after renaming). | `ListInput` |
| `GET /tenants/{tenant}/firewall/rules` | Firewall rules of a tenant (draft), in order. |  |
| `POST /tenants/{tenant}/firewall/rules` | Adds a rule to the draft (checked against the field schema and the tenant's lists). | `RuleInput` |
| `DELETE /tenants/{tenant}/firewall/rules/{id}` | Deletes a rule from the draft. |  |
| `PUT /tenants/{tenant}/firewall/rules/{id}` | Replaces a rule. | `RuleInput` |
| `POST /tenants/{tenant}/firewall/simulate` | Simulates draft or candidate firewall, managed WAF and route CRS rules against sampled traffic without activating them (M11, PLAN §5.8). | `SimulateInput` |
| `GET /tenants/{tenant}/firewall/waf` | Managed ruleset settings (draft); without settings the tenant runs in monitor mode. |  |
| `PUT /tenants/{tenant}/firewall/waf` | Replaces the managed ruleset settings (draft). | `WafInput` |
| `GET /tenants/{tenant}/security-events` | Security events of a tenant, newest first (kept as the tenant's retention says, ADR-0038). For a tenant pinned to a data region they come from its gateways (ADR-0042). |  |
| `GET /tenants/{tenant}/security/scripts` | Lists observed client-side scripts and browser CSP violation reports across gateways (M11). |  |

## iceberg

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /tenants/{tenant}/iceberg/{bucket}/v1/config` | The catalog's configuration (no prefix, no overrides). |  |
| `GET /tenants/{tenant}/iceberg/{bucket}/v1/namespaces` | Lists namespaces (top level, or below `parent`). |  |
| `POST /tenants/{tenant}/iceberg/{bucket}/v1/namespaces` | Creates a namespace. |  |
| `DELETE /tenants/{tenant}/iceberg/{bucket}/v1/namespaces/{ns}` | Removes an empty namespace. |  |
| `GET /tenants/{tenant}/iceberg/{bucket}/v1/namespaces/{ns}` | A namespace with its properties. |  |
| `HEAD /tenants/{tenant}/iceberg/{bucket}/v1/namespaces/{ns}` | Whether a namespace exists. |  |
| `POST /tenants/{tenant}/iceberg/{bucket}/v1/namespaces/{ns}/properties` | Updates and removes namespace properties. |  |
| `POST /tenants/{tenant}/iceberg/{bucket}/v1/namespaces/{ns}/register` | Registers an existing metadata file as a table. |  |
| `GET /tenants/{tenant}/iceberg/{bucket}/v1/namespaces/{ns}/tables` | Lists a namespace's tables. |  |
| `POST /tenants/{tenant}/iceberg/{bucket}/v1/namespaces/{ns}/tables` | Creates a table (or stages it: `stage-create`). |  |
| `DELETE /tenants/{tenant}/iceberg/{bucket}/v1/namespaces/{ns}/tables/{table}` | Forgets a table; `purgeRequested=true` removes its files. |  |
| `GET /tenants/{tenant}/iceberg/{bucket}/v1/namespaces/{ns}/tables/{table}` | Loads a table with the S3 settings for its files. |  |
| `HEAD /tenants/{tenant}/iceberg/{bucket}/v1/namespaces/{ns}/tables/{table}` | Whether a table exists. |  |
| `POST /tenants/{tenant}/iceberg/{bucket}/v1/namespaces/{ns}/tables/{table}` | Commits requirements and updates to a table. |  |
| `POST /tenants/{tenant}/iceberg/{bucket}/v1/namespaces/{ns}/tables/{table}/metrics` | Accepts scan and commit reports (ignored). |  |
| `POST /tenants/{tenant}/iceberg/{bucket}/v1/tables/rename` | Renames or moves a table. |  |
| `GET /tenants/{tenant}/r2-catalog` | Lists the tenant's catalogs. |  |
| `GET /tenants/{tenant}/r2-catalog/{bucket}` | A bucket's catalog. |  |
| `POST /tenants/{tenant}/r2-catalog/{bucket}/disable` | Forgets a bucket's catalog and revokes its storage key; the files stay. |  |
| `POST /tenants/{tenant}/r2-catalog/{bucket}/enable` | Turns a bucket into an Iceberg warehouse: a catalog row and a storage key for its clients. |  |
| `POST /tenants/{tenant}/r2-sql/query/{bucket}` | Runs a statement over the bucket's catalog (ADR-0159 §6): `{ "query", "warehouse" }` answers `{ request_id, schema, rows, metrics }` in Cloudflare's envelope. |  |

## logs

| Endpoint | Purpose | Body |
|---|---|---|
| `DELETE /tenants/{tenant}/credentials/{credential}/data` | Erases the traffic records, usage and quota counters of one API key or OAuth client (tenant admins, e.g. on request of the person the key belongs to). The traffic log filtered by the credential is the matching export. |  |
| `GET /tenants/{tenant}/live` | Requests per second, error rates and latency of the tenant, overall, per route and per node. |  |
| `GET /tenants/{tenant}/live/ws` | The same as a WebSocket: a JSON snapshot every two seconds (closed after an hour). |  |
| `GET /tenants/{tenant}/log-exports` | Log export destinations with their status. |  |
| `POST /tenants/{tenant}/log-exports` | Adds a destination; it receives records from now on. | `ExportInput` |
| `DELETE /tenants/{tenant}/log-exports/{id}` | Removes a destination. |  |
| `PUT /tenants/{tenant}/log-exports/{id}` | Renames a destination, changes its streams or switches it on or off. | `ExportUpdate` |
| `GET /tenants/{tenant}/retention` | Retention periods of the tenant (readable with the configuration or the audit permission). |  |
| `PUT /tenants/{tenant}/retention` | Sets the retention periods (tenant admins: shortening them deletes data at the next hourly run, so editors and tokens cannot). | `Retention` |
| `GET /tenants/{tenant}/traffic` | Traffic log of a tenant, newest first. Readable with the configuration or the audit permission. For a tenant pinned to a data region the records come from its gateways (`x-opngw-partial` counts gateways that did not answer; page with `before_at`). |  |
| `GET /tenants/{tenant}/usage` | Tenant-wide API usage metering summary and quota utilization. |  |
| `GET /tenants/{tenant}/usage/export` | Exports granular daily tenant usage for billing (`format=csv` or `format=json`). |  |

## organizations

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /tenants/{tenant}/audit` | Audit log of a tenant. |  |
| `GET /tenants/{tenant}/audit/export` | Export of a tenant's audit records with their hashes (JSON Lines). |  |
| `POST /tenants/{tenant}/export` | Exports the tenant: an archive encrypted with the passphrase (`application/octet-stream`). | `TenantExportInput` |

## pipelines

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /tenants/{tenant}/pipelines/v1/pipelines` | The tenant's pipelines. |  |
| `POST /tenants/{tenant}/pipelines/v1/pipelines` | Creates a pipeline from its SQL (`INSERT INTO <sink> SELECT … FROM <stream>`). |  |
| `DELETE /tenants/{tenant}/pipelines/v1/pipelines/{id}` | Removes a pipeline; its staged records are removed in the background. |  |
| `GET /tenants/{tenant}/pipelines/v1/pipelines/{id}` | A pipeline by id or name. |  |
| `GET /tenants/{tenant}/pipelines/v1/sinks` | The tenant's sinks. |  |
| `POST /tenants/{tenant}/pipelines/v1/sinks` | Creates a sink: a bucket of the tenant and the files' format. |  |
| `DELETE /tenants/{tenant}/pipelines/v1/sinks/{id}` | Removes a sink no pipeline uses. |  |
| `GET /tenants/{tenant}/pipelines/v1/sinks/{id}` | A sink by id or name. |  |
| `GET /tenants/{tenant}/pipelines/v1/streams` | The tenant's streams. |  |
| `POST /tenants/{tenant}/pipelines/v1/streams` | Creates a stream. |  |
| `DELETE /tenants/{tenant}/pipelines/v1/streams/{id}` | Removes a stream no pipeline uses. |  |
| `GET /tenants/{tenant}/pipelines/v1/streams/{id}` | A stream by id or name. |  |
| `PATCH /tenants/{tenant}/pipelines/v1/streams/{id}` | Changes a stream's `http` and `worker_binding` (the rest is fixed). |  |
| `POST /tenants/{tenant}/pipelines/v1/validate_sql` | Checks a pipeline's SQL against its stream. |  |

## pki

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /tenants/{tenant}/certificates` | Certificates of a tenant. |  |
| `POST /tenants/{tenant}/certificates` | Issues a certificate from the tenant mTLS CA (for targets or API consumers). | `CertificateRequest` |
| `GET /tenants/{tenant}/certificates/{serial}/pem` | Certificate with intermediate as PEM bundle (no private key). |  |
| `POST /tenants/{tenant}/certificates/{serial}/revoke` | Revokes a certificate; it appears in the next CRL. |  |

## realtime

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /tenants/{tenant}/realtime/apps` | The tenant's realtime apps. |  |
| `POST /tenants/{tenant}/realtime/apps` | Creates a realtime app; its secret is not shown again. | `RealtimeAppInput` |
| `DELETE /tenants/{tenant}/realtime/apps/{id}` | Deletes a realtime app; its open sessions end when their clients leave. |  |
| `PATCH /tenants/{tenant}/realtime/apps/{id}` | Renames a realtime app. | `RealtimeAppInput` |
| `GET /tenants/{tenant}/realtime/kit/{app}/meetings` | The app's meetings. |  |
| `POST /tenants/{tenant}/realtime/kit/{app}/meetings` | Creates a meeting. | `MeetingInput` |
| `GET /tenants/{tenant}/realtime/kit/{app}/meetings/{meeting}` | One meeting. |  |
| `PATCH /tenants/{tenant}/realtime/kit/{app}/meetings/{meeting}` | Changes a meeting; `INACTIVE` refuses joins. | `MeetingInput` |
| `GET /tenants/{tenant}/realtime/kit/{app}/meetings/{meeting}/participants` | The meeting's participants. |  |
| `POST /tenants/{tenant}/realtime/kit/{app}/meetings/{meeting}/participants` | Adds a participant and answers its token. | `ParticipantInput` |
| `DELETE /tenants/{tenant}/realtime/kit/{app}/meetings/{meeting}/participants/{participant}` | Removes a participant: its token is refused from then on. |  |
| `POST /tenants/{tenant}/realtime/kit/{app}/meetings/{meeting}/participants/{participant}/token` | A new token for a participant; older ones stop working. |  |
| `GET /tenants/{tenant}/realtime/kit/{app}/presets` | The app's presets. |  |
| `POST /tenants/{tenant}/realtime/kit/{app}/presets` | Creates or replaces a preset by name. | `PresetView` |
| `DELETE /tenants/{tenant}/realtime/kit/{app}/presets/{preset}` | Deletes a preset. |  |
| `GET /tenants/{tenant}/realtime/sessions` | Open SFU sessions of the tenant's apps, newest first (from the media nodes' reports). |  |
| `GET /tenants/{tenant}/realtime/turn/keys` | The tenant's TURN keys. |  |
| `POST /tenants/{tenant}/realtime/turn/keys` | Creates a TURN key; its API token is not shown again. | `TurnKeyInput` |
| `DELETE /tenants/{tenant}/realtime/turn/keys/{id}` | Deletes a TURN key: every credential issued under it ends with the next snapshot. |  |
| `GET /tenants/{tenant}/realtime/turn/keys/{id}` | One TURN key. |  |
| `PATCH /tenants/{tenant}/realtime/turn/keys/{id}` | Renames a TURN key. | `TurnKeyUpdate` |
| `GET /tenants/{tenant}/realtime/usage` | The tenant's realtime usage per day (TURN keys; SFU apps with ADR-0155). |  |

## storage

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /tenants/{tenant}/storage/buckets` | The tenant's buckets. |  |
| `POST /tenants/{tenant}/storage/buckets` | Creates a bucket. | `BucketInput` |
| `DELETE /tenants/{tenant}/storage/buckets/{name}` | Removes a bucket; storage nodes delete its objects. A bucket that is an Iceberg warehouse keeps its catalog's tables in it, so it is refused until the catalog is disabled. |  |
| `GET /tenants/{tenant}/storage/buckets/{name}/domains/custom` | The bucket's custom domains. |  |
| `POST /tenants/{tenant}/storage/buckets/{name}/domains/custom` | Adds a custom domain. | `CustomDomainInput` |
| `DELETE /tenants/{tenant}/storage/buckets/{name}/domains/custom/{domain}` | Removes a custom domain; the gateways stop serving it. |  |
| `PUT /tenants/{tenant}/storage/buckets/{name}/domains/custom/{domain}` | Changes whether a custom domain serves the bucket, its minimum TLS version and its cache. | `CustomDomainUpdate` |
| `POST /tenants/{tenant}/storage/buckets/{name}/domains/custom/{domain}/verify` | Looks for the domain's TXT record and activates the domain. |  |
| `GET /tenants/{tenant}/storage/buckets/{name}/domains/managed` | The bucket's managed public URL. |  |
| `PUT /tenants/{tenant}/storage/buckets/{name}/domains/managed` | Turns the managed public URL on or off. | `ManagedDomainInput` |
| `GET /tenants/{tenant}/storage/buckets/{name}/lifecycle` | A bucket's lifecycle rules (ADR-0107). |  |
| `PUT /tenants/{tenant}/storage/buckets/{name}/lifecycle` | Replaces a bucket's lifecycle rules (ADR-0107); an empty list removes them. | `BucketLifecycle` |
| `DELETE /tenants/{tenant}/storage/buckets/{name}/object` | Removes an object. |  |
| `GET /tenants/{tenant}/storage/buckets/{name}/object` | An object's metadata. |  |
| `PUT /tenants/{tenant}/storage/buckets/{name}/object` | Stores an object in one request (up to 32 MiB; larger files go through multipart uploads). |  |
| `GET /tenants/{tenant}/storage/buckets/{name}/object/content` | An object's content, streamed as an attachment. |  |
| `POST /tenants/{tenant}/storage/buckets/{name}/object/link` | A presigned link to an object at the public S3 endpoint (`[hosting] storage_endpoint`). | `ObjectLinkInput` |
| `GET /tenants/{tenant}/storage/buckets/{name}/objects` | Objects and folders directly below a prefix. |  |
| `GET /tenants/{tenant}/storage/buckets/{name}/policy` | The bucket's policy: public prefixes, signed URLs and CORS. |  |
| `PUT /tenants/{tenant}/storage/buckets/{name}/policy` | Replaces the bucket's policy. | `BucketPolicy` |
| `GET /tenants/{tenant}/storage/buckets/{name}/replication` | Where a bucket is kept and how its replicas are doing (ADR-0139). |  |
| `POST /tenants/{tenant}/storage/buckets/{name}/signed-urls` | Issues a signed URL for one object. | `SignedUrlInput` |
| `POST /tenants/{tenant}/storage/buckets/{name}/signed-urls/revoke` | Revokes every signed URL of the bucket by replacing its signing key. |  |
| `POST /tenants/{tenant}/storage/buckets/{name}/uploads` | Starts a multipart upload (parts of at least 5 MiB except the last, at most 32 MiB each). | `ObjectUploadInput` |
| `DELETE /tenants/{tenant}/storage/buckets/{name}/uploads/{upload}` | Abandons a multipart upload and its parts. |  |
| `POST /tenants/{tenant}/storage/buckets/{name}/uploads/{upload}/complete` | Completes a multipart upload. | `ObjectUploadComplete` |
| `PUT /tenants/{tenant}/storage/buckets/{name}/uploads/{upload}/parts/{number}` | Stores one part of a multipart upload. |  |
| `GET /tenants/{tenant}/storage/buckets/{name}/usage` | Objects and bytes of a bucket. |  |
| `GET /tenants/{tenant}/storage/buckets/{name}/versioning` | A bucket's versioning (ADR-0107). |  |
| `PUT /tenants/{tenant}/storage/buckets/{name}/versioning` | Enables or suspends versioning (ADR-0107); it cannot be switched off again. | `BucketVersioning` |
| `GET /tenants/{tenant}/storage/keys` | The tenant's access keys (without secrets). |  |
| `POST /tenants/{tenant}/storage/keys` | Creates an access key; the response holds the secret, which is not shown again. | `KeyInput` |
| `DELETE /tenants/{tenant}/storage/keys/{id}` | Revokes an access key. |  |

## stream

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /tenants/{tenant}/stream` | Videos of the tenant (Cloudflare's filters: `after`/`start`, `before`/`end`, `limit`, `status`, `creator`, `search`, `asc`, `include_counts`). |  |
| `POST /tenants/{tenant}/stream` | A basic upload (`multipart/form-data` with `file`, up to 200 MB) or the creation of a tus upload (`Tus-Resumable: 1.0.0`, `Upload-Length`, `Upload-Metadata`; `direct_user=true` accepted): `201` with `Location` (the upload URL, no credential needed) and `stream-media-id`. |  |
| `POST /tenants/{tenant}/stream/clip` | A clip of a ready video (`clippedFromVideoUID`, `startTimeSeconds`, `endTimeSeconds`). |  |
| `POST /tenants/{tenant}/stream/copy` | Upload by URL (`input`, or the deprecated `url`), downloaded in the background. |  |
| `POST /tenants/{tenant}/stream/direct_upload` | A one-time upload URL for a creator (`maxDurationSeconds` required, `expiry` at most six hours ahead, default 30 minutes). |  |
| `GET /tenants/{tenant}/stream/keys` | Signing keys of the tenant. |  |
| `POST /tenants/{tenant}/stream/keys` | A new signing key; `pem` and `jwk` (base64) are shown only now. |  |
| `DELETE /tenants/{tenant}/stream/keys/{key}` | Revokes a signing key; its tokens stop working. |  |
| `DELETE /tenants/{tenant}/stream/webhook` | Removes the tenant's webhook. |  |
| `GET /tenants/{tenant}/stream/webhook` | The tenant's webhook. |  |
| `PUT /tenants/{tenant}/stream/webhook` | Sets the tenant's webhook (`notificationUrl`); a new secret every time. |  |
| `DELETE /tenants/{tenant}/stream/{uid}` | Deletes a video and its files. |  |
| `GET /tenants/{tenant}/stream/{uid}` | One video. |  |
| `POST /tenants/{tenant}/stream/{uid}` | Changes a video (`meta`, `creator`, `allowedOrigins`, `requireSignedURLs`, `thumbnailTimestampPct`, `scheduledDeletion`, `maxDurationSeconds`, `uploadExpiry`). |  |
| `POST /tenants/{tenant}/stream/{uid}/token` | A signed token for a video (`id` + `pem` of a key, or the tenant's managed key; `exp` at most 24 hours ahead, default 1 hour; `nbf`, `downloadable`, `accessRules`). |  |

## tenants

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /tenants/{tenant}/deletion` | The deletion that covers a tenant, for its members (the countdown in the console). |  |

## turnstile

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /tenants/{tenant}/challenges/widgets` | The tenant's Turnstile widgets in Cloudflare's envelope, without their secrets. |  |
| `POST /tenants/{tenant}/challenges/widgets` | Creates a widget; the answer carries its secret. |  |
| `DELETE /tenants/{tenant}/challenges/widgets/{sitekey}` | Deletes a widget; its tokens stop verifying. |  |
| `GET /tenants/{tenant}/challenges/widgets/{sitekey}` | A widget with its secret. |  |
| `PUT /tenants/{tenant}/challenges/widgets/{sitekey}` | Changes a widget's name, domains, mode, difficulty and Cloudflare's other fields. |  |
| `POST /tenants/{tenant}/challenges/widgets/{sitekey}/rotate_secret` | Gives a widget a new secret. The old one keeps verifying for two hours unless `invalidate_immediately` is set. |  |

## user directories

| Endpoint | Purpose | Body |
|---|---|---|
| `GET /tenants/{tenant}/realms` | User directories of a tenant. |  |
| `POST /tenants/{tenant}/realms` | Creates a user directory. | `RealmInput` |
| `DELETE /tenants/{tenant}/realms/{realm}` | Deletes a user directory with all its people and applications. |  |
| `GET /tenants/{tenant}/realms/{realm}` | A user directory. |  |
| `PUT /tenants/{tenant}/realms/{realm}` | Changes a user directory (everything but the domain). | `RealmInput` |
| `DELETE /tenants/{tenant}/realms/{realm}/assets/{owner}/{kind}` | Removes a picture. |  |
| `PUT /tenants/{tenant}/realms/{realm}/assets/{owner}/{kind}` | Uploads a picture (PNG, JPEG, WebP or ICO, at most 512 KiB). `owner` is the id of the directory or of one of its applications, `kind` one of `logo`, `logo_dark`, `background`, `favicon`. |  |
| `GET /tenants/{tenant}/realms/{realm}/attributes` | Lists the custom profile fields of this directory. |  |
| `DELETE /tenants/{tenant}/realms/{realm}/attributes/{key}` | Deletes a profile field and its values. |  |
| `PUT /tenants/{tenant}/realms/{realm}/attributes/{key}` | Defines a profile field or changes its label. | `AttributeInput` |
| `PUT /tenants/{tenant}/realms/{realm}/branding` | Changes the look of the sign-in pages. | `Branding` |
| `GET /tenants/{tenant}/realms/{realm}/clients` | Applications of a user directory. |  |
| `POST /tenants/{tenant}/realms/{realm}/clients` | Registers an application; the secret is returned once. | `ClientInput` |
| `DELETE /tenants/{tenant}/realms/{realm}/clients/{client}` | Deletes an application; its refresh tokens end. |  |
| `GET /tenants/{tenant}/realms/{realm}/clients/{client}` | An application. |  |
| `PUT /tenants/{tenant}/realms/{realm}/clients/{client}` | Changes an application (everything but its kind). | `ClientInput` |
| `PUT /tenants/{tenant}/realms/{realm}/clients/{client}/branding` | Changes the look of the sign-in pages for one application. | `Branding` |
| `POST /tenants/{tenant}/realms/{realm}/clients/{client}/secret` | Replaces the secret of an application at once. |  |
| `GET /tenants/{tenant}/realms/{realm}/groups` | Names of the groups in a directory; with `details=true` each with `managed_by`. |  |
| `POST /tenants/{tenant}/realms/{realm}/groups` | Creates an empty group. | `GroupInput` |
| `DELETE /tenants/{tenant}/realms/{realm}/groups/{group}` | Deletes a group and its memberships. |  |
| `GET /tenants/{tenant}/realms/{realm}/invitations` | Open invitations. |  |
| `POST /tenants/{tenant}/realms/{realm}/invitations` | Invites a person; an earlier invitation to the address ends. | `InviteInput` |
| `DELETE /tenants/{tenant}/realms/{realm}/invitations/{email}` | Withdraws an invitation. |  |
| `GET /tenants/{tenant}/realms/{realm}/organizations` | Organizations. |  |
| `POST /tenants/{tenant}/realms/{realm}/organizations` | Creates an organization. | `OrganizationInput` |
| `DELETE /tenants/{tenant}/realms/{realm}/organizations/{org}` | Deletes an organization with its memberships; the people stay. |  |
| `GET /tenants/{tenant}/realms/{realm}/organizations/{org}` | An organization. |  |
| `PUT /tenants/{tenant}/realms/{realm}/organizations/{org}` | Changes, disables or enables an organization. | `OrganizationInput` |
| `GET /tenants/{tenant}/realms/{realm}/organizations/{org}/members` | Members of an organization. People are invited with `invitations` (`organization_id`). |  |
| `DELETE /tenants/{tenant}/realms/{realm}/organizations/{org}/members/{user}` | Removes a person from an organization; tokens for it cannot be refreshed. |  |
| `PUT /tenants/{tenant}/realms/{realm}/organizations/{org}/members/{user}` | Adds a person to an organization or replaces the roles in it. | `RoleIds` |
| `DELETE /tenants/{tenant}/realms/{realm}/organizations/{org}/sso` | Deletes the connection; linked people's SSO sessions end, domains and SCIM stay. |  |
| `GET /tenants/{tenant}/realms/{realm}/organizations/{org}/sso` | The organization's SSO: connection, service provider settings, domains, tokens, links. |  |
| `PUT /tenants/{tenant}/realms/{realm}/organizations/{org}/sso` | Creates or changes the organization's connection. | `ConnectionInput` |
| `GET /tenants/{tenant}/realms/{realm}/organizations/{org}/sso/audit` | Audit trail of the organization's SSO and SCIM, newest first. |  |
| `POST /tenants/{tenant}/realms/{realm}/organizations/{org}/sso/domains` | Claims a domain; answers the TXT record to create. | `DomainInput` |
| `DELETE /tenants/{tenant}/realms/{realm}/organizations/{org}/sso/domains/{domain}` | Gives up a domain. |  |
| `POST /tenants/{tenant}/realms/{realm}/organizations/{org}/sso/domains/{domain}/verify` | Looks for the TXT record and marks the domain verified. |  |
| `POST /tenants/{tenant}/realms/{realm}/organizations/{org}/sso/scim-tokens` | Creates a SCIM token for the organization's provider (shown once). | `ScimTokenInput` |
| `DELETE /tenants/{tenant}/realms/{realm}/organizations/{org}/sso/scim-tokens/{id}` | Revokes a SCIM token. |  |
| `POST /tenants/{tenant}/realms/{realm}/organizations/{org}/sso/setup-links` | Creates a setup link for the customer's IT (shown once). | `SetupLinkInput` |
| `DELETE /tenants/{tenant}/realms/{realm}/organizations/{org}/sso/setup-links/{id}` | Revokes a setup link. |  |
| `POST /tenants/{tenant}/realms/{realm}/organizations/{org}/sso/test` | Starts a test sign-in: open the link in a browser. No session or account is created; the outcome is stored as `last_test`. |  |
| `GET /tenants/{tenant}/realms/{realm}/providers` | Lists this directory's upstream OIDC providers. |  |
| `POST /tenants/{tenant}/realms/{realm}/providers` | Registers an upstream OIDC provider and seals its client secret. | `ProviderInput` |
| `DELETE /tenants/{tenant}/realms/{realm}/providers/{provider}` | Removes a provider from the sign-in page and ends its users' federated sessions. |  |
| `GET /tenants/{tenant}/realms/{realm}/roles` | Roles, by name. |  |
| `POST /tenants/{tenant}/realms/{realm}/roles` | Creates a role. | `RoleInput` |
| `DELETE /tenants/{tenant}/realms/{realm}/roles/{role}` | Deletes a role; nobody has it any more. |  |
| `PUT /tenants/{tenant}/realms/{realm}/roles/{role}` | Changes a role (not where it is given); counts from the next token on. | `RoleInput` |
| `POST /tenants/{tenant}/realms/{realm}/rotate-key` | Replaces the signing key; the old one stays published until its tokens have expired. |  |
| `GET /tenants/{tenant}/realms/{realm}/sso` | SSO connections of a directory, by name, with the earliest certificate expiry. |  |
| `GET /tenants/{tenant}/realms/{realm}/users` | People of a user directory. |  |
| `DELETE /tenants/{tenant}/realms/{realm}/users/{user}` | Deletes a person with everything of them (cannot be undone). |  |
| `GET /tenants/{tenant}/realms/{realm}/users/{user}` | A person. |  |
| `PUT /tenants/{tenant}/realms/{realm}/users/{user}` | Changes a person, disables or enables the account. | `UserUpdate` |
| `GET /tenants/{tenant}/realms/{realm}/users/{user}/attributes` | Reads the custom profile values of a person. |  |
| `PUT /tenants/{tenant}/realms/{realm}/users/{user}/attributes` | Replaces the custom profile values of a person. Omit a key to clear it. |  |
| `GET /tenants/{tenant}/realms/{realm}/users/{user}/export` | Everything stored about a person (GDPR Art. 15 and 20). |  |
| `GET /tenants/{tenant}/realms/{realm}/users/{user}/groups` | Names of the person's groups. |  |
| `PUT /tenants/{tenant}/realms/{realm}/users/{user}/groups` | Replaces the person's group membership. | `GroupsInput` |
| `GET /tenants/{tenant}/realms/{realm}/users/{user}/providers` | Lists external identities linked to a person. |  |
| `DELETE /tenants/{tenant}/realms/{realm}/users/{user}/providers/{provider}` | Unlinks an external identity. |  |
| `PUT /tenants/{tenant}/realms/{realm}/users/{user}/providers/{provider}` | Associ­ates an upstream subject without guessing from an e-mail address. | `LinkInput` |
| `POST /tenants/{tenant}/realms/{realm}/users/{user}/recovery` | Creates a link with which a person sets a new password or passkey. | `RecoveryInput` |
| `GET /tenants/{tenant}/realms/{realm}/users/{user}/roles` | Roles a person has everywhere in the directory. |  |
| `PUT /tenants/{tenant}/realms/{realm}/users/{user}/roles` | Replaces them (roles of the kind `directory`). | `RoleIds` |
| `POST /tenants/{tenant}/realms/{realm}/users/{user}/sign-out` | Ends all sessions and refresh tokens of a person. |  |
| `DELETE /tenants/{tenant}/realms/{realm}/users/{user}/totp` | Removes the second factor of a person who lost it. |  |
| `POST /tenants/{tenant}/realms/{realm}/verify-domain` | Looks for the TXT record of the domain; from then on the sign-in pages are reachable. |  |

# Request bodies

Fields marked * are required.

## ApiInput

- `name`*: Name, unique within the tenant.

## ApiKeyInput

- `expires_in_days`: Lifetime in days; empty = no expiry.
- `name`*: Label, e.g. the consuming application.
- `scopes`: Granted scopes.

## ApiSchema

- `document`*: The OpenAPI 3.x document (JSON).
- `mode`*: `off`, `monitor` (violations are security events) or `block` (400).

## ApplicationInput

- `manifest`: `opngw.yaml` to import; authoritative when present.
- `starter`

## AttributeInput

- `kind`*
- `label`*

## Branding

- `background`: Color of the page behind the card, `#rrggbb`.
- `background_dark`: The same in dark mode.
- `layout`
- `links`: Links below the card.
- `primary`: Color of buttons and links, `#rrggbb`.
- `primary_dark`: The same in dark mode.
- `radius`: Corner radius in pixels (0–32).
- `texts`: Texts per language.
- `theme`
- `title`: Name shown instead of the realm's or application's name.

## BrowserEgress

- `allow_networks`*: Networks such as `10.0.5.0/24` or `fd12:3456::/48`; IPv4 prefixes of at least /8, IPv6 of at least /16. Loopback, the runner's own and the control plane's addresses stay refused whatever is listed.

## BrowserLimits

- `max_concurrent_sessions`*: Open sessions at once, connected or not: 1–200 (default 10).
- `max_keep_alive_ms`*: Longest `keep_alive` a session may ask for, ms: 10 000–1 200 000 (default 600 000).
- `new_sessions_per_minute`*: New sessions per minute: 1–180 (default 60).
- `quick_actions_per_minute`*: Quick actions per minute: 1–1 800 (default 600).

## BucketInput

- `name`*: 3–63 lowercase letters, digits and hyphens, beginning and ending with a letter or digit; unique in the installation.

## BucketLifecycle

- `rules`*: Empty: no rules.

## BucketPolicy

- `cors`
- `public_prefixes`: Keys the bucket's managed URL and custom domains serve (`GET`, `HEAD`); other keys answer 404 there. Empty: every key (while the bucket is public at all).
- `signed_urls`

## BucketVersioning

- `status`: `Enabled` or `Suspended`; none when it was never enabled (only in answers).

## CachePurgeInput

- `all`: Purge every cached entry belonging to this tenant.
- `host`: Optional host filter (without port).
- `paths`: Exact paths (`/catalog/1`) or prefix wildcards (`/catalog/*`) to purge (at most 100).
- `tags`: Cache tags (`Cache-Tag` / `Surrogate-Key` values) to purge (at most 50).

## CertificateRequest

- `common_name`*: Common name.
- `csr`: PKCS#10 request (PEM); if absent, a key pair is generated and returned once.
- `key_algorithm`: Algorithm of a generated key (default `ecdsa_p256`).
- `names`: DNS names or IP addresses.
- `pkcs12_password`: If set, also return the generated key and chain as PKCS#12 with this password.
- `profile`*: `server` (targets) or `client` (consumers).
- `validity_days`: Validity in days (default 90, at most 397).

## ChangesTokenInput

- `claims`: The claims (`request.jwt.claims`), e.g. `identityClaims(identity)`; `{}` is `anon`.
- `ttl`: Lifetime in seconds, 10 to 3600 (default 600).

## ClientInput

- `home_url`: Address of the application (for links back).
- `kind`*: Kind; cannot be changed later.
- `logout_uris`: Where people may be sent after signing out (exact).
- `name`*: Name, shown on the sign-in pages.
- `organizations`: Whether tokens are for an organization of the person.
- `redirect_uris`: Where codes may be sent (exact).
- `scopes`: API scopes it may ask for.

## ConfigDocument

- `apis`: APIs with their versions and OpenAPI documents.
- `format`*: Format version: `1`.
- `lists`: Named lists for rule expressions.
- `pools`: Target pools.
- `routes`: Routes.
- `rules`: Custom firewall rules in order.
- `waf`

## ConnectionInput

- `attributes`: Directory attribute key → provider attribute or claim.
- `client_secret`: OIDC client secret: absent = keep, empty = remove, otherwise replace.
- `config`*: Protocol settings.
- `default_roles`: Organization roles of every member (tenant only).
- `enabled`: Use it for discovery and sign-in. A setup link can switch it on after a successful test.
- `enforcement`
- `group_roles`: Group → roles (tenant only).
- `jit`: Create unknown people of the verified domains (tenant only).
- `name`*: Name shown to people.
- `saml_metadata`: SAML metadata (XML); fills entity id, sign-on URL and certificates.

## CreateContainerRegistry

- `host`*
- `name`*
- `password`*: Password or access token; write-only.
- `username`*

## CreateZoneInput

- `dnssec`: Enable live `DNSSEC` signing (`ECDSAP256SHA256`, generates CSK and `DS` record).
- `name`*: Zone apex domain (e.g. `example.com`).
- `soa_mname`: Primary nameserver FQDN in SOA (defaults to `ns1.<zone>`).
- `soa_rname`: Responsible mailbox in SOA DNS format (defaults to `hostmaster.<zone>`).
- `ttl`: Default zone & SOA TTL in seconds (30–86400, default 300).

## CustomDomainInput

- `cache`
- `domain`*: A host the organization controls, e.g. `assets.example.com` (no wildcards).
- `enabled`
- `min_tls`: `1.2` (default) or `1.3`.

## CustomDomainUpdate

- `cache`
- `enabled`
- `min_tls`

## DatabaseInput

- `max_bytes`: Size limit in bytes (default 1 GiB, at most 10 GiB).
- `name`*: 1–63 lowercase letters, digits and hyphens; unique in the tenant.
- `read_replication`

## DatabaseUpdate

- `read_replication`*

## DeployInput

- `environment`*: Environment from the manifest, e.g. `production`.
- `images`: Image per component, pinned by digest (`registry/name@sha256:…`); required for components built from source, optional for those with an `image`.

## DeploymentDnsApplyRequest

- `allow_deletes`: Must be explicitly `true` to remove opngw-owned records omitted from this revision. When `false` (default), planned `delete` entries are reported as `skipped`.

## DeploymentDnsPlanRequest

- `dns_provider_id`*
- `records`*

## DestinationInput

- `address`*: The inbox mail is forwarded to.

## DetectInput

- `branch`
- `installation_id`: Read through this GitHub installation of the tenant (private repositories).
- `path`: Directory of the application inside the repository; empty for the root.
- `repository`*: HTTPS URL of a GitHub repository.
- `token`: Or with this token (private repositories without an installation); never stored.

## DirectoryInput

- `algorithms`: Accepted algorithms (default RS256, ES256, EdDSA).
- `audiences`*: Accepted audiences (at least one).
- `introspection`
- `issuer`*: Expected `iss` claim.
- `jwks_uri`*: HTTPS URL of the JWKS.
- `name`*: Name, unique within the tenant.

## DnsProviderChoice

- `provider_id`*: A DNS provider of the tenant (`/tenants/{tenant}/dns-providers`): Cloudflare, Technitium or Hetzner.

## DnsProviderRequest

- `kind`*: `cloudflare`, `hetzner`, `technitium` or `webhook`.
- `name`*: Name, unique in the tenant.
- `propagation_seconds`: Seconds to wait for propagation before validation (default 30, at most 600).
- `secret`: Cloudflare, Hetzner or Technitium API token, or webhook bearer token (optional for webhooks).
- `url`: Webhook base URL (must start with a prefix allowed in `[acme] dns_webhooks`) or Technitium base URL (a prefix allowed in `[dns.technitium] allowed_urls`).

## DnsRecordInput

- `health_pool`: Optional pool name/id (or `"@gateways"`) for live health-based `A`/`AAAA` filtering.
- `name`*: Owner name relative to the zone (`"@"` for apex, `"api"`, `"*.app"`).
- `rtype`*: Record type (`A`, `AAAA`, `CNAME`, `TXT`, `MX`, `NS`, `SRV`, `CAA`).
- `ttl`: Record TTL in seconds (30–86400, default 300).
- `values`*: One or more record values in presentation format.

## DnsRecordPreviewRequest

- `content`*: The value in zone-file form: an address, a host, the TXT text, `10 mail.example.com` (MX), `10 5 5060 sip.example.com` (SRV), `0 issue "letsencrypt.org"` (CAA).
- `kind`*: `A`, `AAAA`, `CNAME`, `TXT`, `MX`, `SRV`, `CAA` or `NS` (deployment DNS declarations: `A`, `AAAA`, `CNAME`).
- `name`*: A name the tenant owns (ADR-0115): a route or application host, a name under a verified domain of the tenant or its organization, or the tenant's own pending `_opngw-verification.<host>` record. Deployment DNS declarations take route hosts only.

## DomainInput

- `domain`*: E-mail domain, e.g. `contoso.com`.

## EabKeyRequest

- `name`*: Display name (e.g. the target or team).

## EmailDomainInput

- `domain`: The full domain instead of `zone` and `subdomain` (its zone is taken to be the domain).
- `subdomain`: Labels in front of the zone, e.g. `mail` for `mail.example.com`; empty or missing for the zone itself.
- `zone`: The DNS zone, e.g. `example.com`.

## EmailDomainSettings

- `drop_suppressed_recipients`: Drop suppressed recipients instead of failing the send.
- `enabled`: Turns sending on or off (wrangler's `email sending enable`/`disable`).

## EmailKeyInput

- `allowed_from`*: 1–20 domains or addresses on the tenant's sending domains.
- `application_id`: Ties the key to an application of the tenant (shown in the console and the audit log).
- `name`*: 1–100 characters.
- `smtp`: Also an SMTP submission credential (needs `application_id`): the key gets a username (ADR-0108 §10).

## EmailOnboardingInput

- `dns`
- `name`*: The domain: a zone (`example.com`) or a subdomain of one (`mail.example.com`).
- `provider_id`: The DNS provider of `auto` (`/tenants/{tenant}/dns-providers`); default the one the domain uses, else the tenant's only provider that manages records.
- `purpose`
- `routing_subdomain`: Receive at `<routing_subdomain>.<name>` (e.g. `in`) instead of the domain itself: the way to receive next to Microsoft 365/Exchange or another provider at the apex.
- `takeover_apex`: Receive at a name whose MX records point at another provider. opngw still never changes those records; they have to be replaced by hand.
- `verify`: Verify right away (default `false`: records take a while to propagate).
- `zone`: The DNS zone when `name` is a subdomain (`example.com` for `mail.example.com`); default the name itself. The zone's existing mail records are surveyed and kept.

## EmailWebhookInput

- `application_id`: Only events of this application's messages.
- `description`: At most 200 characters.
- `events`: Event types (default all).
- `url`*: `https://…` (`http://` only to localhost).

## EnvironmentPatch

- `dns`

## EventInput

- `payload`: JSON the waiting step returns (at most 1 MiB).
- `type`*: The event type the workflow waits for.

## ExportInput

- `endpoint`*: `https://…` (webhook, OTLP) or `tls://host:port` (syslog).
- `kind`*: `webhook`, `syslog` or `otlp`.
- `name`*: Label.
- `streams`*: `traffic`, `security_events`, `audit` (at least one).
- `token`: OTLP only: bearer token for the collector (stored sealed).

## ExportUpdate

- `enabled`: Switch sending on or off.
- `name`: Label.
- `streams`: Exported streams.

## ForeignKeyChange

- `columns`*
- `dry_run`
- `name`: Default: the current name.
- `on_delete`
- `on_update`
- `references`*

## ForeignKeyInput

- `columns`*
- `dry_run`
- `name`: Default: `<table>_<columns>_fkey`.
- `on_delete`: `no_action` (default), `restrict`, `cascade`, `set_null` or `set_default`.
- `on_update`
- `references`*
- `schema`: Default `public`.
- `table`*

## GroupInput

- `name`*

## GroupsInput

- `groups`*

## ImportInput

- `access`*: Who may call the route (as for routes).
- `api_id`: API to import into; absent = the API named `name` (created if missing).
- `document`*: The OpenAPI 3.x document (JSON).
- `dry_run`: Only report what would change.
- `host`: Host of the route; absent = the host of the first server URL, empty = any host.
- `mode`: Validation mode: `monitor` (default), `block` or `off`.
- `name`: Name of the API; absent = `info.title` of the document.
- `pool_id`*: Target pool of the route.
- `status`: State of the version (default `draft` for a new version, unchanged for an existing one).
- `version`: Version the document describes (created if missing); absent = the API itself.

## IndexChange

- `dry_run`
- `name`*

## IndexInput

- `columns`*: Key columns, at least one.
- `dry_run`: Only return the statements.
- `method`: PostgreSQL: `btree` (default), `hash`, `gin`, `gist`, `spgist` or `brin`.
- `name`: Default: `<table>_<columns>_idx`.
- `schema`: `main` in SQLite; `public` by default in PostgreSQL.
- `table`*
- `unique`
- `where`: A partial index's `WHERE` expression.

## InstanceInput

- `id`: The instance's id (1–100 characters of `[A-Za-z0-9_-]`, unique per workflow and environment); default: its UUID.
- `params`: Parameters the workflow gets as `event.payload` (JSON, at most 1 MiB).

## InviteInput

- `client_id`: Application the person goes to afterwards.
- `email`*: Address.
- `language`: Language of the mail: `en` (default) or `de`.
- `mail`: `false`: no mail, the link is passed on by hand.
- `organization_id`: Organization the person becomes a member of; people with an account can be invited too.
- `roles`: Roles in it.

## KeyInput

- `buckets`: Bucket names; empty: every bucket of the tenant, including later ones.
- `name`*: 1–100 characters.
- `write`

## LinkInput

- `subject`*

## ListInput

- `items`*: Items, e.g. IP addresses and networks.
- `name`*: Name (`a-z`, `0-9`, `_`).

## LiveUrlInput

- `expires_in_ms`: How long it may be used to connect, ms (default 300 000, at most 3 600 000).
- `mode`: `view` (default) or `interactive`.
- `target`

## ManagedDnsReconcileRequest

- `abort_on_drift`: When `true` (default), any externally modified, unmarked, zone-mismatched, or missing owned record aborts reconciliation before any provider mutation occurs.
- `allow_deletes`: Must be explicitly `true` to delete orphaned opngw-owned records no longer declared by the latest deployed revision. Defaults to `false`.

## ManagedDomainInput

- `enabled`*

## ManifestInput

- `manifest`*: `opngw.yaml` text.

## ManualBranchInput

- `mode`: `schema` (default: the schema and the migration history), `copy` (everything; PostgreSQL at most 5 GiB) or `empty`.
- `name`*: 1–30 lowercase letters, digits and `-`, starting with a letter; unique per application. A PostgreSQL branch's standalone database is named after it (unique in the tenant).

## MeetingInput

- `preferred_region`: Accepted for `RealtimeKit` compatibility; meetings run on the app's media node.
- `record_on_start`
- `status`: `ACTIVE` or `INACTIVE`.
- `title`

## MessageInput

- `body`*
- `content_type`: `json` (default), `text` or `bytes`.
- `delay_seconds`: 0–43200.

## ObjectLinkInput

- `expires_seconds`: Lifetime in seconds (default 300, at most 3600).
- `key`*

## ObjectRestoreInput

- `backup`: A backup's id, `latest` (the default), or `none`: start the objects empty (only together with a move to another runner).
- `runner`: The runner to move the objects to; allowed only when the runner that holds them is not an approved runner any more. Left out, such a move goes to the runner with the fewest workloads.

## ObjectUploadComplete

- `key`*
- `parts`*: Every part, by ascending number.

## ObjectUploadInput

- `content_type`
- `key`*

## OrganizationInput

- `disabled`: Whether tokens for it are refused.
- `name`*: Name, unique in the directory.

## ParticipantInput

- `custom_participant_id`*
- `name`*
- `picture`
- `preset_name`*

## PolicyChange

- `dry_run`
- `name`
- `roles`
- `using`: Absent: unchanged; `null`: removed; an expression: the new `USING`.
- `with_check`: Absent: unchanged; `null`: removed; an expression: the new `WITH CHECK`.

## PolicyInput

- `command`: `all` (default), `select`, `insert`, `update` or `delete`.
- `dry_run`
- `name`*
- `permissive`: `false`: `RESTRICTIVE`. Default `true`.
- `roles`: Role names, `public` (default), `current_user` or `session_user`.
- `schema`: Default `public`.
- `table`*
- `using`: Rows a statement may see or change (not for `insert`).
- `with_check`: Rows a statement may write (not for `select` and `delete`).

## PoolInput

- `circuit_breaker`: Circuit breaker, e.g. `{"consecutive_failures": 5, "open_ms": 30000}`; absent = off.
- `health_check`: Active health check (fields default as in the gateway configuration).
- `name`*: Name, unique within the tenant.
- `protocol`: `http1` (default) or `http2`: HTTP/2 to the targets, for gRPC (h2c without `tls`).
- `slow_start_ms`: Slow start in ms (1000–600000) for targets returning to rotation; absent = off.
- `targets`*: Target addresses `host:port` (plain HTTP/1.1 until M4).
- `tls`: Connect to the targets with mTLS (target certificates from the tenant CA).

## PortalInput

- `allowed_scopes`: Scopes developers may request on self-service API keys.
- `default_key_ttl_days`: Lifetime in days for self-service API keys (1–365, default 90).
- `description`: Short description shown on the landing page (at most 500 characters).
- `enabled`*: Whether the developer portal is active.
- `max_keys_per_user`: Maximum active self-service keys per developer user (1–50, default 5).
- `public_docs`: Allow unauthenticated read-only access at `/portal/{tenant}`.
- `self_service_keys`: Allow authenticated tenant members to mint and revoke their own scoped API keys.
- `title`: Portal heading shown to developers (at most 120 characters).

## PortalKeyInput

- `name`*: Key label (1–100 characters).
- `scopes`*: Requested scopes (non-empty subset of `portal.allowed_scopes`).

## PostgresCreateInput

- `allow`: Ignored: standalone databases have no public endpoint anymore (ADR-0083).
- `grants`: `default` (the application role may use everything the owner creates) or `explicit`.
- `name`*: 1–40 lowercase letters, digits and `-`, starting with a letter; unique in the tenant. The database is named after it (`-` becomes `_`), the roles `<name>_owner` and `<name>_app`.
- `owner`: `default` or `bypass-rls` (the owner bypasses row-level security).
- `version`: `16`, `17` or `18` (default `18`).

## PostgresDeleteInput

- `confirm`*: The database's name.

## PostgresRestoreInput

- `at`*: RFC 3339; within the last seven days (the backups kept).

## PostgresStandaloneRestoreInput

- `at`*: RFC 3339; within the last seven days (the backups kept).

## PostgresUpgradeInput

- `at`: When to start (RFC 3339, within 30 days); default now.
- `confirm`*: The resource or database name, typed by the person: the database restarts.

## PresetView

- `id`
- `name`*
- `permissions`

## PreviewOpenInput

- `base`: The branch it would go into (default: the default branch); its environment is where the preview's database branches come from.
- `branch`*: The branch it shows; builds read it from the application's repository.
- `images`: Ready images by component (no build for them), as for a deployment.
- `title`

## ProviderInput

- `credentials_secret_id`: Reference to a write-only platform secret (required for remote cloud/hypervisor providers; optional for a local Docker Unix socket).
- `kind`*
- `name`*
- `settings`*

## PublicCertificateRequest

- `challenge`: `http-01` (default), `tls-alpn-01` or `dns-01`.
- `dns_provider_id`: DNS provider of the tenant (required for `dns-01`).
- `hosts`*: DNS names; each must be the host of one of the tenant's routes. `*.example.com` (DNS-01 only) needs a route host directly below `example.com` or the route host `*.example.com`.

## QueryInput

- `role`: PostgreSQL: `app` (default) or `owner` (needs `config:deploy`); SQLite has none.
- `sql`*: One statement, at most 64 KiB.
- `write`: Commit what it changes; read-only otherwise (needs `config:deploy`).

## RealmInput

- `audience`: `aud` of access tokens (default: derived from the id).
- `domain`: Host of the sign-in pages, e.g. `id.example.com`; cannot be changed later (it is the issuer).
- `name`*: Name, unique in the tenant (also among its token issuers).
- `passwords`: Whether passwords are offered next to passkeys.
- `require_mfa`: Whether applications require MFA. An update that omits it keeps the current policy.
- `sign_up`: Whether people can create accounts themselves.

## RealtimeAppInput

- `name`*

## RecoveryInput

- `language`: `en` (default) or `de`.
- `show`: `true`: no mail, the link is passed on by hand.

## RedeployInput

- `source`: `deployment` (default) or `current`.

## RedriveInput

- `ids`: Message ids of the dead-letter queue (at most 1000); missing: every message, which is refused when other queues share the dead-letter queue.

## ReplicasInput

- `component`*
- `environment`*
- `replicas`: `null` removes the override, so the manifest decides again.

## RestoreInput

- `at`*: RFC 3339; within the last seven days (the backups kept).

## Retention

- `security_event_days`*: Security events: 1–365 days (default 90).
- `traffic_days`*: Traffic log: 1–90 days (default 14).
- `usage_days`*: Requests per API version: 30–400 days (default 90).

## RoleIds

- `roles`*: Ids.

## RoleInput

- `description`: What it is for.
- `kind`*: Where it is given; cannot be changed later.
- `manage_members`: Whether it lets members manage their organization.
- `name`*: Name, as in tokens: lower-case letters, digits, `-`, `_`.
- `permissions`: Permissions.

## RotateAcmeKey

- `restart`: Deploy the environment again at once, so its components get the new key; otherwise they get it with the next deployment. The old key stays valid for 24 hours either way.

## RotateInput

- `overlap_hours`: Hours the old key keeps working (default 24, 0 = revoke immediately).

## RouteInput

- `access`*: Who may call the route: `{"public": true}`, `{"api_key": {"scopes": []}}` and/or `{"oauth": {"directory": "<directory id>", "scopes": []}}`. Routes are denied by default.
- `api_id`*: API of the route.
- `cache`: Tenant-isolated response caching: `{"default_ttl_seconds": 60, "tiered": true}`.
- `cors`: CORS, e.g. `{"origins": ["https://app.example.com"], "credentials": true}`.
- `host`: Exact (`api.example.com`) or wildcard (`*.example.com`) host; empty = any host.
- `max_body_bytes`: Largest request body in bytes (1 byte – 1 GiB, capped by each node's own limit); absent = the node's limit.
- `pool_id`*: Target pool.
- `prefix`*: Path prefix, e.g. `/users`.
- `quotas`: Quotas, e.g. `[{"key": "credential", "requests": 10000, "period": "month"}]`.
- `rate_limits`: Rate limits, e.g. `[{"key": "ip", "requests": 100, "window_seconds": 60}]`; keys `ip`, `credential`, `route`.
- `retries`: Retries, e.g. `{"attempts": 2, "per_try_timeout_ms": 1000, "on": [502, 503, 504]}`; only requests without a body are retried.
- `rewrite`: Rewrites, e.g. `{"prefix": "/v1", "request_headers": {"set": {"x-tenant": "acme"}}, "response_headers": {"remove": ["server"]}}`.
- `strip_prefix`: Remove the prefix before forwarding.
- `timeout_ms`: Time to the response head in ms (1–300000), all attempts included; absent = the node's request timeout.
- `version`: Version of the API the route belongs to (its name); absent = unversioned.
- `waiting_room`: Waiting room for traffic peaks: `{"max_active_users": 500, "new_users_per_minute": 100}`.
- `wasm_plugins`: `proxy-wasm` plugins executed on request/response headers (M13).
- `websockets`: Forward WebSocket upgrades; with CORS only allowed origins may connect.

## RoutingDomainInput

- `enabled`*: Receive mail for the domain (it must be a verified sending domain).
- `subaddressing`: `user+tag@` reaches the rule of `user@` (default `true`).
- `subdomain`: Receive at `<subdomain>.<domain>` (e.g. `mail`); empty for the sending domain itself. Default: the current setting, else the domain itself.
- `takeover_apex`: Receive at a name whose MX records point at another provider (e.g. Microsoft 365). Without it such a name is refused with `409 foreign_mx`: opngw never takes a domain's mail over by default.

## RowSecurityInput

- `dry_run`
- `enabled`*
- `forced`: `true`: also for the table's owner (`FORCE`); `false`: `NO FORCE`; absent: unchanged.

## RuleInput

- `action`*: What happens on a match.
- `description`: Shown in security events.
- `enabled`: Disabled rules are not deployed.
- `expression`*: Condition (ADR-0019).
- `position`: Order (lower first); new rules go last when omitted.

## ScimTokenInput

- `days`: Lifetime in days, 1 to 365 (default 365).
- `name`*: Name, e.g. "Okta".

## SecretInput

- `value`*: Up to 64 KiB of text.

## SendInput

- `attachments`: Files, at most 32.
- `bcc`: Receive the message without appearing in its headers.
- `cc`: Copies, in the headers.
- `from`*: `noreply@example.com`, `Shop <noreply@example.com>` or `{address, name}`, on a verified sending domain of the tenant (and allowed for the sending key or binding). For a raw message: the envelope sender, equal to the address of its `From` header.
- `headers`: Custom headers after Cloudflare's rules: `X-…` (except `X-Opngw-…`) and the allowlist (ADR-0117 §5).
- `html`: HTML; with `text`, a multipart/alternative message.
- `raw`: Deprecated (`…/email/sending/send_raw`): a whole MIME message, base64; with it only `from` and `to`.
- `reply_to`: Where replies go.
- `subject`: 1–998 characters (structured messages).
- `text`: Plain text; `text`, `html` or both.
- `to`: Recipients (an address or a list); To, Cc and Bcc together at most 50, at least one.
- `unsubscribe`: opngw: adds a one-click unsubscribe link (RFC 8058) for the message's only recipient.

## SendRawInput

- `from`*: The envelope sender, on a verified sending domain.
- `mime_message`*: The whole MIME message (RFC 5322 headers and body), as text.
- `recipients`*: The envelope recipients.

## SetupLinkInput

- `hours`: Hours, 1 to 168 (default 72).

## SignInInput

- `client`: An existing web client of that directory; its secret is replaced at the next deployment. Without it the next deployment creates a client.
- `directory`*

## SignedUrlInput

- `expires_seconds`: Lifetime in seconds (default 3600, at most the policy's `max_expires_seconds`).
- `key`*: The object key (1–1024 bytes).
- `method`: `GET`, `HEAD`, `PUT` or `DELETE`.

## SimulateInput

- `compare_with_deployed`: Compare candidate results with the tenant's currently deployed configuration (default true).
- `crs`: Candidate route CRS policy: omit to inherit the draft route's CRS, send `null` to simulate removing CRS, or send an object to test a candidate CRS configuration.
- `limit`: Maximum number of live samples to fetch from gateways (default 100, max 500).
- `lists`: Candidate named lists; omitted inherits the tenant's draft lists.
- `route_id`: Optional route to focus on: inherits its draft/deployed CRS policy and filters live gateway samples to this route's `host/prefix`.
- `rules`: Candidate custom rules; omitted inherits the tenant's enabled draft rules.
- `samples`: Optional caller-supplied samples (max 1000). When omitted, sanitized samples are fetched live from connected gateways (respecting tenant region pinning).
- `waf`

## SourceInput

- `auto_deploy`: Deploy on every push to the branch (only with an installation).
- `branch`
- `host`: The route's host of a Workers project whose Wrangler file has no routes (ADR-0122); kept by later deployments.
- `installation_id`: Read the repository through this GitHub installation of the tenant (instead of a token).
- `path`
- `repository`*: HTTPS URL, e.g. `https://github.com/acme/shop`.
- `token`: Token for a private repository: absent keeps the stored one, empty removes it.

## SuppressionCreate

- `email`*
- `expires_at`: RFC 3339; omitted or `null` = never.
- `note`: At most 1,000 characters.
- `scope`

## SuppressionImport

- `items`*: At most 1,000 items like the create call's body (a plain address string also works).

## SuppressionInput

- `address`*
- `detail`: Why, for people (at most 200 characters).

## TenantExportInput

- `passphrase`*: At least 12 characters; needed again for the import.

## TokenInput

- `name`*: 1–100 characters.

## TranslateInput

- `branch`
- `build_output`: The output of the project's build with the generated Dockerfile (at most 1 MiB, its end is enough): a cf CLI project (`cloudflare.config.ts`) is then translated from the configuration the build wrote (ADR-0122 addendum 2026-12-05), as deployments do.
- `files`: File contents by path relative to the project directory; read are `wrangler.json`, `wrangler.jsonc`, `wrangler.toml`, `package.json`, `.dev.vars.example` and `cloudflare.config.ts`.
- `host`: The route's host when the configuration has no routes (the stand-in for `workers.dev`).
- `installation_id`
- `path`
- `repository`: `https://github.com/<owner>/<repo>` (instead of `files`).
- `token`: Token for a private repository; not stored.

## TrustInput

- `environments`: Environments push tokens may deploy (default: every one but previews).
- `subject`*: Pattern of the `sub` claim: `repo:<owner>/<name>:ref:refs/heads/main`, `repo:<owner>/<name>:ref:refs/tags/v*`, `repo:<owner>/<name>:environment:production` or `repo:<owner>/<name>:pull_request`.

## TurnKeyInput

- `application_id`
- `name`*

## TurnKeyUpdate

- `name`*

## UpdateContainerRegistry

- `host`*
- `password`*: Password or access token; write-only.
- `username`*

## UserUpdate

- `disabled`*: A disabled account cannot sign in; its sessions and tokens end.
- `display_name`*: Name.

## ValueInput

- `base64`
- `expiration`: Seconds since the epoch; at least 60 seconds ahead. Not with `expiration_ttl`.
- `expiration_ttl`: Seconds from now; at least 60. Not with `expiration`.
- `metadata`: Any JSON value, at most 1024 bytes.
- `text`

## VariableInput

- `value`*

## VersionInput

- `name`*: Name: 1–32 characters `a-z`, `0-9`, `.`, `-` (e.g. `2`, `2024-06`).
- `status`: Initial state (default `draft`).

## VersionUpdate

- `link`: Migration documentation (https URL), sent as `Link`.
- `status`*: New state; `stable` deprecates the previous stable version.
- `sunset_at`: Planned end (RFC 3339), sent as `Sunset` while deprecated.

## WafInput

- `ddos`: Adaptive L7 `DDoS` protection: `{"mode": "mitigate", "sensitivity": 3, "trigger_requests": 50, "client_burst_limit": 20, "action": "challenge"}`.
- `disabled`: Disabled categories.
- `exceptions`: Ignored findings.
- `leaked_credentials`: Leaked-credential checks: `{"mode": "flag", "paths": ["/login"], "fields": ["password"]}`.
- `mode`*: `off`, `monitor` or `block`.
- `response`: Response inspection: `{"mode": "mask", "disabled": [], "max_body_bytes": 262144, "mask": "[REDACTED]"}`.
- `script_monitoring`: Client-side script monitoring: `{"mode": "report_only", "allowed_sources": ["self"]}`.
- `sequences`: Multi-step abuse sequence detection rules.
- `spam`: Spam heuristics: `{"enabled": true, "honeypots": ["website"], "duplicates": 3, "bursts": 10}`.
