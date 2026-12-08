# Realtime database changes (ADR-0170)

A change stream's events pushed over WebSockets to browsers, apps and services, Supabase Realtime
"Postgres Changes" compatible, every event checked per subscriber before it is sent. Builds on
the change stream ([database-changes.md](references/database-changes.md)).

## Manifest

```text
resources:
  db:
    kind: postgres                  # or sqlite
    changes:
      tables: [todos, messages]
      realtime:                     # or realtime: true
        tables: [todos]             # default: every captured table
        deletes: { todos: keys }    # keys | none per table; defaults below
        anon: false                 # accept subscribers without a token (claims {}, role anon)
        rules:                      # SQLite only, one per realtime table, required
          todos: { owner: user_id } # all | { owner: <column> } (= sub) | { scope: <scope> } (in scopes)
```

- PostgreSQL: no `rules` (validation error); the table's RLS policies decide. SQLite: realtime
  tables must be named (`realtime.tables` or `changes.tables`), each with a rule.
- `realtime.tables` must be in `changes.tables` when that is set.
- DELETE defaults: `none` on PostgreSQL tables with RLS enabled (keys reveal ids: e-mail keys,
  counters), `keys` without RLS; SQLite `keys` for rule `all`, else `none`. `keys` sends
  `old_record` = primary key to every subscriber of the table (no check possible).
- Opt-in per environment (previews and database branches from their own manifest). PostgreSQL
  needs a short instance restart (new role `<db>_realtime`, slot `opngw_realtime`): at the next
  deployment, or `POST …/environments/{env}/realtime/changes/apply` / console Apply /
  `opngw db changes realtime apply` (`409 realtime_not_enabled` when the live deployment has no
  `changes.realtime`). Never restarted silently.
- Runner capability `query-claims` required: else deploy/apply answer `409 runner_outdated`
  (names runner and version). Never delivered unchecked instead.

## Who sees what

- PostgreSQL INSERT/UPDATE: the row is read in the instance as the application role with the
  subscriber's claims (`request.jwt.claims`, so `auth.uid()`/`auth.role()`/`auth.has_scope()`
  apply, see [rls-claims.md](references/rls-claims.md)); not returned = not sent. The subscriber gets the row
  as read now, never the logged payload (coalesced: a fast-changing row may skip versions).
  Only selectable columns; on RLS tables `old_record` = primary key only.
- Tables without RLS: grants decide, every subscriber sees every row. Enable RLS on private
  tables before turning realtime on.
- Data-dependent policies are current: every event is checked when it is fanned out.
- Check failed, timed out or out of budget: the event is not delivered (never unchecked).
- Filters (`column=op.value`, `eq neq lt lte gt gte in`, `in.(a,b)` ≤ 100 values, one per
  binding) only narrow. TRUNCATE not delivered; `broadcast`/`presence` not supported.

## Tokens

- Socket: `wss://<api host>/realtime/v1/websocket?apikey=rtpk_…&vsn=1.0.0|2.0.0`. The public key
  `rtpk_…` names the environment and grants nothing (safe in browsers); rotate closes every
  connection (4003).
- Accepted in the join's `access_token` (refresh with an `access_token` frame / `setAuth`):
  1. access token of the environment's `kind: oidc` directory (that resource's client);
  2. changes token from the backend's `kind: realtime` binding:
     `realtime("rtc").createChangesToken({ claims: identityClaims(identity), ttl: 600 })` →
     `{ token, expires_at, public_key }`; ttl 10–3600 s, default 600. Go `CreateChangesToken`,
     Python/Rust `create_changes_token`, C# `CreateChangesTokenAsync`, Java `createChangesToken`.
     Claims only from a verified identity;
  3. none: only with `anon: true`.
  Never API keys, operator sessions or `X-Opngw-Identity`.
- Validity checked at join, refresh, every 60 s and before every send. At `exp`: `system
  token_expired`, channels closed after 30 s without a new token. Disabled user, revoked session,
  revoked changes tokens (`POST …/realtime/changes/tokens/revoke`, raises `token_version`) end
  delivery. A token with another `sub`/issuer closes every channel.

## Clients

```ts
import { RealtimeClient } from "@opngw/sdk"   // or: import { RealtimeClient } from "@supabase/realtime-js"

const client = new RealtimeClient("wss://api.example.com/realtime/v1", publicKey, {
  getAccessToken: () => fetch("/realtime-token").then((r) => r.text()),
})
client
  .channel("todos", { database: "db" })   // database only with several realtime databases; after: cursor
  .on("postgres_changes", { event: "*", schema: "public", table: "todos", filter: "list_id=eq.7" }, (c) => apply(c))
  .on("system", (n) => { if (n.code === "refetch") reload() })
  .subscribe((status, error) => {})
```

- Supabase: `new RealtimeClient(url, { params: { apikey } })`, `client.setAuth(token)`; no
  `database`/`after` (opngw extension `config.opngw`).
- SDK parity (feature `realtime-changes`): Go `NewRealtimeClient(url, key,
  RealtimeClientOptions{AccessToken|GetAccessToken})` → `Channel(name, RealtimeChannelOptions{Database,
  After})` → `OnPostgresChanges(PostgresChangesFilter{Table}, fn)`; Python `RealtimeClient(url,
  key, access_token=…)` (asyncio) → `channel(name, database=…)` → `on("postgres_changes", {...},
  cb)`; Rust `RealtimeClient::new` → `channel(name, RealtimeChannelOptions::database(..))` →
  `on_postgres_changes`; C# `OnPostgresChanges`; Java `onPostgresChanges`.
- Changes are `DatabaseChange` (ADR-0128). The SDK client heartbeats (25 s), refreshes tokens
  60 s before `exp`, reconnects with backoff 1/2/5/10 s and rejoins after the last cursor; forgets
  the cursor on `refetch` (except reason `truncate`). Dev runtimes: no listener.

## Notices, close codes, limits

- `system` codes: `subscribed`, `token_expired`, `rate_limited {dropped}`, `checks_behind`
  (> 10 s behind, channel closed), `slow_consumer`, `refetch {reason: cursor_expired|reset|truncate}`
  (reload data, live from the head).
- Join errors (`phx_reply status error`, `reason` `kind: …`): `unknown_table`, `unknown_schema`,
  `unknown_column`, `invalid_binding`, `invalid_cursor`, `unknown_database`, `database_required`,
  `anon_not_allowed`, `invalid_token`, `too_many_channels`, `too_many_bindings`, `rate_limited`.
- Close codes: 4000 heartbeat timeout (60 s), 4001 kicked (fatal), 4003 key rotated (fatal),
  4008 slow consumer, 4009 no join within 10 s.
- Limits (installation defaults; `GET …/realtime/changes` shows them): 500 connections per
  environment, 2,000 per tenant (`429 too_many_connections`); 100 channels per connection;
  20 bindings per channel; 10 joins/s; 100 events/s per connection; 64 KiB per event
  (`too_large: true`, `record` = primary key); outbound queue 256 frames or 1 MiB; replay with
  `after` ≤ 1,000 events. Order: cursor order per database, at most once live.

## Operate

- API under `…/environments/{env}`: `GET …/changes` (`realtime` per stream: tables, deletes,
  anon, rules, status, head, connections, subscriptions); `GET …/realtime/changes` (public key,
  url, limits); `POST …/realtime/changes/key`, `…/tokens`, `…/tokens/revoke`, `…/apply`;
  `GET …/realtime/changes/connections` (paged); `DELETE …/realtime/changes/connections/{id}`.
  Reads `config:read`, the rest `config:deploy`, audited.
- CLI: `opngw db changes realtime show|apply|key rotate|tokens create|tokens revoke|connections|kick`;
  `opngw db changes listen <db> --table todos [--filter list_id=eq.7] [--access-token …|--claims '{…}'|--anon] [--after <cursor>]`
  (without a token it issues a changes token with empty claims; `OPNGW_REALTIME_TOKEN` also works).
- Console: Database changes → Realtime (tables, rules, live counts, public key + rotate,
  connections, revoke tokens, Apply).
