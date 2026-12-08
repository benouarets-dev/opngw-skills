# Database change streams (ADR-0128)

`changes: true` or `changes: { tables: [...], retention: 1h–7d (default 1d) }` on `kind: sqlite`
and on `kind: postgres` resources opngw runs (not `provider: external`, not `database:`).
PostgreSQL tables are `schema.table` or `table` (= `public.table`). Never captured: tables
starting with `opngw_`/`sqlite_`/`_cf_`, SQLite virtual and shadow tables, PostgreSQL system
schemas and `opngw_*` schemas.

Pushed to browsers over WebSockets with RLS per subscriber (`changes.realtime`, ADR-0170):
[references/realtime-changes.md](references/realtime-changes.md).

## Event

```json
{"id": "db:0000000000000042", "cursor": "0000000000000042", "database": "db",
 "engine": "sqlite", "type": "UPDATE", "schema": "main", "table": "orders",
 "commit_timestamp": "2026-12-05T10:00:00.123Z", "primary_key": {"id": 42},
 "record": {"id": 42, "status": "paid"}, "old_record": {"id": 42}}
```

- `type`: `INSERT`, `UPDATE`, `DELETE`, `TRUNCATE` (PostgreSQL, no rows).
- `cursor`: string-ordered within the stream (SQLite 16 hex digits, PostgreSQL
  `<commit lsn 16 hex>-<n 8 hex>`); opaque. `id` = `<resource>:<cursor>` for de-duplication.
- `old_record`: primary key before the change; full old row only on PostgreSQL with
  `REPLICA IDENTITY FULL`. Tables without a primary key: `primary_key` null.
- Values as the bindings RPC: `bigint`/`numeric`/big integers as strings, `jsonb` as JSON, blobs
  `{"blob": "<base64>"}`. Events > 64 KiB: `record`/`old_record` null, `"too_large": true`.

## Engines

- SQLite: triggers `opngw_changes_<table>_insert|update|delete` write only the key into table
  `opngw_changes` (same transaction; `DROP COLUMN` keeps working). `record` is read when the event
  is read (may be newer; null if deleted since). New tables are captured from the next pass (~2 s).
- PostgreSQL: logical slot `opngw_changes` (`test_decoding`), read by the control plane as role
  `<database>_changes` over the runner; `record` as committed, unchanged TOAST columns left out.
  Every instance runs `wal_level=logical`, `max_slot_wal_keep_size=1GB` (instances restart once
  at their next deployment); a lost slot is recreated, stream `status: reset`.

## API (config:read)

- `GET /api/v1/tenants/{t}/applications/{id}/environments/{env}/changes` → streams with
  `status` (`starting`/`active`/`reset`/`error`), `error`, `head`, `pending`, `oldest_pending_at`.
- `GET …/changes/{resource}/events?after=<cursor>&limit=1–100` → `{"events", "cursor"}`; reading
  consumes nothing. Events stay until every webhook delivered them, at most `retention`.

## Webhooks

```text
changes:
  webhooks:                       # ≤ 10 per resource
    - name: new-orders            # [a-z0-9-], ≤ 40, starts with a letter
      tables: [orders]            # optional; must be captured
      events: [insert, update]    # optional; insert/update/delete/truncate (truncate: PostgreSQL)
      queue: order-events         # a kind: queue resource …
    - name: audit
      workflow: audit             # … or a kind: workflow component (counts as its trigger)
```

- Queue: one message per event, JSON body = event + `"webhook"`, id
  `chg-<resource>-<webhook>-<cursor>` (insert ignores an id still queued). Workflow: one instance
  per event, `params` = event + `"webhook"`, instance id `<webhook>-<cursor>` (existing id =
  delivered).
- At least once, in order, own cursor per webhook (migration 0151). Failure: retry after 1 s,
  doubling to 5 min; events older than `retention` are then `dropped`. New webhook starts at the
  newest event; removed webhook loses cursor and history. The source is trimmed up to the oldest
  webhook cursor.
- SDK: `parseDatabaseChange(body)` (TS), `ParseDatabaseChange` (Go), `parse_database_change`
  (Python), `DatabaseChange::parse` (Rust), `DatabaseChange.Parse` (C#), `DatabaseChange.parse`
  (Java).
- API: `GET …/changes` lists webhooks (`cursor`, `delivered`, `dropped`, `attempts`,
  `next_attempt_at`, `last_error`); `GET …/changes/{db}/webhooks/{w}/deliveries` (100 newest,
  paged by `cursor`); `POST …/changes/{db}/webhooks/{w}/retry` (`config:deploy`, audited).
