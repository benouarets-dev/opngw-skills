# SQLite on opngw: full-text search and read replicas

## Full-text search (FTS5)

As on Cloudflare D1: `CREATE VIRTUAL TABLE … USING fts5(…)`, external content tables with the
triggers that keep them in sync, `MATCH`, `bm25()`, `highlight()`, `snippet()` and `fts5vocab`
tables. Every other virtual table module (`rtree`, `fts3`, `fts4`, …) is refused (`403 denied`).
The index lives in the database file, so backups, point-in-time restores, preview branches and
read replicas carry it. Strata's search columns create exactly this.

## Read replicas and sessions (ADR-0125)

- Enable per database: `PATCH /api/v1/tenants/{tenant}/databases/{id}` with
  `{"read_replication": {"mode": "auto"}}` (D1's REST shape; `disabled` is the default). A replica
  runs on every other database node; the oldest database node keeps the primary.
- Only session queries read from replicas; without a session everything runs on the primary, and
  writes always do.
- D1's Sessions API: `env.DB.withSession("first-unconstrained" | "first-primary" | bookmark)`,
  `session.prepare(…)`, `session.batch(…)`, `session.getBookmark()`. SDKs: TypeScript
  `withSession`, Go `WithSession`, Python `with_session`, Rust `with_session`, C# `WithSession`,
  Java `withSession`.
- Carry the bookmark between requests (a header such as `x-d1-bookmark` or a cookie) for
  read-your-own-writes; bookmarks are opaque strings, larger means later.
- Query API: header `x-opngw-session` (`first-primary`, `first-unconstrained` or a bookmark);
  answers carry `bookmark` and `meta.served_by_primary`. A replica behind a bookmark waits up to
  500 ms, then the primary answers.
- Lag: `GET /v1/databases/{id}/replication` with a query token (`role`, `bookmark`,
  `primary_bookmark`, `lag_commits`, `lag_ms`, `snapshots`, `snapshot_reason`).
- Regions (ADR-0125 addendum): `read_replication.primary_region` on create only (oldest database
  node of that region keeps the primary; `409 primary_region_fixed` on a change) and `regions`
  (replica regions with `auto`, empty = every region; unknown regions `400`). Gateways send a
  binding's queries to the copies in their own region first. `GET …/databases/{id}/replicas`
  (node, region, role, node status) or `opngw db replicas <db>`; `opngw db replication <db>
  --mode auto --regions us,ap`.
