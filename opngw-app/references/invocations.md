# Invocations: cron, workflows, queues and e-mail

The runner calls a component (HTTP port or isolate) on `/.opngw/v1/*` with
`authorization: Bearer $OPNGW_INVOCATION_TOKEN`; check the token in constant time.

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
