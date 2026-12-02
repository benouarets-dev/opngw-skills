# Rule expressions

Typed; errors are reported with their position when the rule is saved, never at runtime. Missing
values are the empty string or `0`.

## Operators

| Kind | Operators |
|---|---|
| Logic | `and`, `or`, `not`, parentheses |
| Compare | `==` `!=` `<` `<=` `>` `>=` |
| Text | `contains`, `starts_with`, `ends_with`, `matches` (regex, linear time; a literal pattern) |
| Membership | `in {"a", "b"}`, `in $list`; addresses accept networks: `ip.src in {"10.0.0.0/8"}` |
| Functions | `lower()`, `len()`, `url_decode()` |

Text in double quotes with `\"` and `\\`. Text comparison is case-sensitive; use `lower()` or
`matches "(?i)…"`.

## Fields

| Field | Type | Value |
|---|---|---|
| `ip.src` | ip | Client address |
| `ip.country` | text | ISO 3166-1 alpha-2, upper case (needs GeoIP on the node) |
| `ip.asn`, `ip.as_org` | int, text | Network of the client (needs GeoIP) |
| `bot.score` | int | 1 automated … 99 person |
| `bot.verified`, `bot.name` | bool, text | Confirmed search engine crawler |
| `tls.ja4` | text | TLS client fingerprint |
| `http.method`, `http.host` | text | |
| `http.path` | text | Path without the version segment |
| `api.version` | text | Version of the route (`2`), however it was selected; empty if unversioned |
| `http.query`, `http.uri` | text | Raw query; path with query |
| `http.user_agent` | text | |
| `http.content_length` | int | |
| `http.header["name"]` | text | Request header |
| `http.cookie["name"]` | text | Cookie |
| `http.arg["name"]` | text | Query parameter |
| `auth.method` | text | `api_key`, `oauth` or empty |
| `auth.subject`, `auth.client_id`, `auth.key_id` | text | After authentication |

## Limits

4 KiB of source, 256 nodes, nesting depth 32, 16 regexes per rule; 200 rules and 50 lists per
tenant.

## Pitfalls

- `http.path` and `http.uri` are the path the route sees: with the route prefix, without the segment
  that selects an API version. One rule covers `/shop/admin`, `/v2/shop/admin` and `Api-Version: 2`.
  The same holds for `path_prefix` of WAF exceptions. Use `api.version` to tell versions apart.
- `http.path` is not percent-decoded: `/shop/%61dmin` is another path for the rule, but not for most
  applications. Protect an endpoint by its own route and `access` or by scopes in the application; use
  path rules in addition. `url_decode(http.path)` narrows the gap.
- `http.path starts_with "/admin"` also matches `/administrator`; write
  `http.path == "/admin" or http.path starts_with "/admin/"`.
- A missing user agent is `http.user_agent == ""`.
- Do not build allow rules on headers a client can set.
