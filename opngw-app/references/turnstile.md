# Turnstile on opngw (ADR-0160)

Cloudflare Turnstile's widget script, its API and `siteverify`, with a proof of work instead of
Cloudflare's challenge: no cookie, no fingerprint, no third party. Existing integrations only
swap the host `challenges.cloudflare.com` for the installation's challenges host
(`[hosting.challenges] host`, e.g. `challenges.example.com`). Without one, the paths are under
the console origin, below `/api/v1` then `turnstile/v0/`.

## Widgets

Console → Turnstile, or Cloudflare's API with another base URL (`config:read`, `config:write`):

```text
GET|POST         /client/v4/accounts/<tenant>/challenges/widgets          (also /api/v1/tenants/<tenant>/…)
GET|PUT|DELETE   …/challenges/widgets/<sitekey>
POST             …/challenges/widgets/<sitekey>/rotate_secret {invalidate_immediately}
```

Body: `name` (1–254), `mode` (`managed`, `non-interactive`, `invisible`), `domains` (≤ 10
lowercase hosts; a domain allows its subdomains; empty = every host), opngw's `difficulty`
(12–22 leading zero bits, default 16); `bot_fight_mode`, `clearance_level`, `ephemeral_id`,
`offlabel`, `region` are echoed. Lists leave `secret` out. A rotated secret verifies for 2 h
unless `invalidate_immediately`. At most 1000 widgets per tenant.

## Page

```html
<script src="https://challenges.example.com/turnstile/v0/api.js" async defer></script>
<form method="post">
  <div class="cf-turnstile" data-sitekey="0x4AAAAAAA…" data-action="signup"></div>
</form>
```

Implicit rendering of `.cf-turnstile` (`data-callback`, `data-error-callback`,
`data-expired-callback`, `data-theme`, `data-size`, `data-response-field-name`,
`data-execution`, `data-refresh-expired`), or `?render=explicit&onload=fn` and
`turnstile.render(el, { sitekey, action, cdata, callback })`, `reset`, `remove`,
`getResponse`, `isExpired`, `execute`, `ready`. The token lands in `cf-turnstile-response`.

## Server

```js
const r = await fetch("https://challenges.example.com/turnstile/v0/siteverify", {
  method: "POST",
  body: new URLSearchParams({ secret, response: token, remoteip, idempotency_key }),
});
const { success, hostname, action, cdata, "error-codes": errors } = await r.json();
```

Form-encoded or JSON. A token is valid 300 s and verifies once; again only with the same
`idempotency_key`. Errors: `missing-input-secret`, `invalid-input-secret`,
`missing-input-response`, `invalid-input-response`, `timeout-or-duplicate`, `bad-request`,
`internal-error`. Check `hostname` and `action` yourself. No binding or SDK helper: it is one
HTTP call in every language.

Test keys work without a widget: site keys `1x00000000000000000000AA` (pass),
`2x00000000000000000000AB` (fail), `3x00000000000000000000FF` (click); secrets
`1x0000000000000000000000000000000AA` (pass), `2x…AA` (fail), `3x…AA` (spent); token
`XXXX.DUMMY.TOKEN.XXXX`.

## Not like Cloudflare

The proof of work raises the cost of mass submissions; it is no bot detection (no behavioural
scoring). `managed` never shows a puzzle. Widget errors: `110100` unknown site key, `110200`
host not in `domains`, `110420`/`110430` invalid action/cData, `600010` challenge failed. No
pre-clearance cookies, no Turnstile analytics.
