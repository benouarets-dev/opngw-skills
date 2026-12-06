# PostgreSQL extensions and vector search (ADR-0126)

## Extensions

`extensions: [...]` on a `kind: postgres` resource opngw runs (not `provider: external`, not a
standalone `database:`). The superuser runs `CREATE EXTENSION IF NOT EXISTS "<name>" CASCADE;
ALTER EXTENSION "<name>" UPDATE` in the database at every start, in schema `public`.

Allow-list: `vector` (pgvector 0.8.7), `postgis` (3.6.4, no raster), `pg_trgm`, `btree_gin`,
`btree_gist`, `citext`, `cube`, `earthdistance`, `fuzzystrmatch`, `hstore`, `intarray`, `isn`,
`lo`, `ltree`, `pgcrypto`, `seg`, `tablefunc`, `tcn`, `tsm_system_rows`, `tsm_system_time`,
`unaccent`, `uuid-ossp`, `bloom`, `dict_int`. Refused: anything else (`pgvector` → use `vector`;
`dblink`, `postgres_fdw`, `file_fdw`, `pg_stat_statements`, untrusted languages). Removing one
does not drop it.

`vector` and `postgis` exist only in opngw's image (`<registry>/postgres:<major>-<release>`, the
official alpine image plus both). A deployment that lists them for an instance still pinned to
the official image fails with `409 extension_unavailable`: upgrade the database first (ADR-0106).

Strata: `vectorIndex(name).on(col).hnsw({ metric, m?, efConstruction? })` or
`.ivfflat({ metric, lists })`, metric `cosine` | `l2` | `euclidean` | `innerProduct` | `l1`
(HNSW only); `cosineDistance`, `l2Distance`, `innerProduct`, `l1Distance` in `select` and
`orderBy` (ascending = nearest). Go: `strata.CosineDistance`, `strata.L2Distance`,
`strata.InnerProduct`, `strata.L1Distance`, `strata.NewVectorIndex`.

## Vector indexes (`kind: vectorize`)

```text
resources:
  db: { kind: postgres }
  embeddings:
    kind: vectorize
    binding: VECTORIZE          # name in env for isolates
    dimensions: 768             # optional: the first write fixes them (1–1536)
    metric: cosine              # cosine | euclidean | dot-product
    store: db                   # default: the only kind: postgres run by opngw; none → error
    metadata_indexes: { genre: string, year: number }   # at most 10
```

- Stored as `opngw_vectorize."<resource>"` (HNSW, m 16, ef_construction 64) in the store; the
  bindings proxy creates it as the owner role. A changed metric rebuilds the HNSW index; changed
  dimensions are refused (`400 invalid`).
- SDKs: TS `vectorize("embeddings")` / `env.embeddings` with Cloudflare's API (`insert`,
  `upsert`, `query(vector, { topK, namespace, returnValues, returnMetadata: "none" | "indexed" |
  "all", filter })`, `queryById`, `getByIds`, `deleteByIds`, `describe`); Go `env.Vectorize`,
  Python `env.vectorize` (sync and `aio`), Rust `Env::vectorize`, C# `env.Vectorize`
  (`QueryAsync`, …), Java `env.vectorize`.
- RPC: `POST /v1/vectorize/{name}/insert|upsert|query|get_by_ids|delete_by_ids`,
  `GET /v1/vectorize/{name}`. Mutations answer `{mutationId, count, ids}` and are synchronous.
- Scores: cosine similarity (high best), L2 distance, negative dot product (low best).
- Filters: `$eq $ne $in $nin $lt $lte $gt $gte`, dot paths, AND; any property (metadata indexes
  only speed it up and decide `returnMetadata: "indexed"`, strings cut to 64 bytes).
- Limits: 1000 vectors or ids per call, ids and namespaces 64 bytes, metadata 10 KiB, `topK`
  1–100 (≤ 50 with values or all metadata), filter < 2048 bytes.
- Needs agent 0.1.6 on the runner (older proxies answer `404 unknown_call`). Dev runtimes keep
  vectors in memory with the same semantics.
