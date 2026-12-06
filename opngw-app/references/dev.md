# Local development with `opngw dev`

`opngw dev` runs the application on the developer's machine without Docker, like `wrangler dev`
(opngw ADR-0124): isolate components in a local workerd, container components as processes with
their presets' steps, every binding from the SDK's local runtime (state in `.opngw/dev/`), a
gateway on `:8787`, cron and queue triggers, captured email and live reload.

```sh
opngw dev                                    # local bindings
opngw dev --remote                           # the bindings of the first environment other than production
opngw dev --remote --remote-env staging      # another environment
opngw dev --remote --remote-env production   # production only when named like this
```

With `--remote` every binding call goes through the installation to the runner of the
environment's live deployment, whose bindings proxy holds the credentials; the developer's machine
never gets a password, key or token of the environment (opngw ADR-0124 §10).

- Needs `opngw login` (or `OPNGW_TOKEN`) with the permission to deploy the application; every call
  is audited `application.binding_call` (binding, method, status; no data).
- `--env production` alone is refused: production only with `--remote-env production`.
- Durable Objects, their containers and the PostgreSQL accessor stay local.
- Bodies have at most 4 MiB each way; a call takes at most two minutes.

Errors keep the bindings RPC's form (`{"error": {"code", "message"}}`) with the code in
`x-opngw-error`:

| Code | Status | Meaning |
|---|---|---|
| `not_deployed` | 409 | The environment has no live deployment. |
| `not_bound` | 409 | Its bindings haven't reached its runner yet. |
| `runner_unavailable` | 503 | The runner isn't connected, or its agent predates `--remote`. |
| `production_not_named` | 403 | Production without `--remote-env production`. |
| `timeout` | 504 | The binding didn't answer in time. |
| `too_large` | 413 / 502 | A body over 4 MiB. |
| `not_supported` | 501 | An installation without `--remote` (before v0.2.0), or a call that stays local. |
