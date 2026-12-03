---
name: opngw
description: "Start here for anything about opngw, the self-hosted open-source API gateway and application platform. Explains the model and routes to the right opngw skill: building and hosting applications (opngw.yaml manifest, buckets, databases), installing, configuring, authentication, identity verification, protection, API versions, certificates, operations, moving tenants and the management API."
license: AGPL-3.0-only (text), MIT (code examples and starters)
metadata:
  version: "0.1.10"
---

# opngw

opngw is a self-hosted, multi-tenant API gateway in Rust. Applications stay private; the gateway
terminates TLS, authenticates callers, filters attacks, limits traffic and forwards the request with
a signed identity.

## Pick the skill

| Task | Skill |
|---|---|
| Build a new application or API, or put an existing one behind opngw | `opngw-app` |
| Host it on opngw: application manifest, builds from GitHub, buckets, SQLite, PostgreSQL | `opngw-app` |
| Get gateway, control plane, consoles or the command line tool running | `opngw-install` |
| Write `opngw.yaml`, preview, apply, deploy, run it in a pipeline | `opngw-config` |
| Let callers in: API keys, sign-in with a user directory, OAuth/OIDC tokens, scopes | `opngw-auth` |
| Verify `X-Opngw-Identity` in an application, any language | `opngw-identity` |
| Rate limits, quotas, firewall, WAF, bots, CORS, request validation | `opngw-protection` |
| Run several API versions, deprecate and retire them | `opngw-versions` |
| TLS certificates, mTLS to targets, internal ACME | `opngw-certificates` |
| Errors, logs, metrics, audit, log export, backups, restore, moving a tenant | `opngw-operations` |
| Automate through the management API | `opngw-api` |

For "build me an application with opngw" start with `opngw-app`; it names the others when needed. If
a skill is not installed, install all of them (below) rather than guessing.

## Model

```text
Organization ─ members, verified domains
└─ Tenant ─ the unit of isolation; tokens and API keys belong to one tenant
   ├─ Pool ─ targets (host:port) with health checks
   ├─ API ─ versions and OpenAPI documents
   ├─ Route ─ host + path prefix → pool, with access, limits, rewrites, CORS
   ├─ Rules, lists, WAF ─ firewall of the tenant
   ├─ User directories ─ people, applications, sign-in pages on an own domain
   ├─ Token issuers and API keys ─ who may call
   ├─ Applications ─ manifest, environments, secrets, deployments on runner nodes
   └─ Buckets and databases ─ object storage, SQLite; PostgreSQL per application environment
```

- **Draft and deployment.** Changes go to the tenant's draft. Nothing is live before a deployment;
  a deployment can be rolled back. API keys, token issuers,
  user directories and certificates are the exception: live at once. Applications have their own
  deployments per environment, independent of the tenant's draft.
- **Moving a tenant.** A tenant exports into one encrypted archive and imports into another
  installation (`opngw-operations`).
- **Control plane and gateways.** The control plane holds the configuration and pushes signed
  snapshots; gateways keep serving the last one if it is down. A gateway also runs alone from a TOML
  file, which is what local development uses.
- **Two consoles.** The tenant console is public, the platform console (nodes, organizations) is
  private.

## Rules that always hold

1. **Denied by default.** Every route states its `access`. `public: true` is a decision, not a
   shortcut to make a call work.
2. **Verify the identity header in every application**, also in private networks.
3. **No secrets in `opngw.yaml`**, in the repository or in command arguments. Tokens and keys come
   from the environment or a secret store; they are shown once.
4. **Dry run first:** `opngw config apply -f opngw.yaml --dry-run`. A section in the file replaces
   **all** objects of its kind; leave a section out to keep it.
5. **Deploying changes live traffic.** Show the dry run and get the user's agreement before
   `--deploy`, unless they asked for the deployment.
6. **Unknown fields are rejected.** Look fields up in `opngw-config`, do not invent them.

## Keep the skills current

The skills carry the version of opngw they describe (`metadata.version` in the frontmatter); they are
tested against the code of that version. Compare it with `opngw --version` and update on a difference:

```sh
npx skills update                                   # Node.js
pnpm dlx skills update
uvx --refresh --from "git+https://github.com/benouarets-dev/opngw-skills" opngw-skills update
```

Facts newer than the skills: the installation's own `GET /api/v1/openapi.json`.

## Status

opngw is before release 1.0: no published images, packages or crates yet, so it is built from source
(`opngw-install`). Still open on the roadmap, so do not design for them: PostgreSQL as the control
plane's database and a highly available control plane (managed PostgreSQL for applications
exists), Kubernetes; for hosted applications preview environments per pull request, running
workflow schedules and events, the containerd runner, dedicated builder nodes and external build
registries, migrations from `migrations/` on deploy; read replicas of SQLite databases; bucket
versioning, lifecycle rules, public buckets and custom domains; single sign-on per organization of
a user directory (M20), billing (M21), outbound mail (M22), canary and weighted routing.
