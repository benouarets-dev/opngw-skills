# Images on opngw (ADR-0131)

Cloudflare Images' transformations, with the same options, limits and 9xxx error codes.

## Enable

```text
resources:
  images: { kind: images, binding: IMAGES, origins: [cdn.example.net, "*.assets.example.org"] }
```

One `kind: images` resource turns on URL transformations on every host of the application and
gives components the binding. `origins` (lower-case host names, optional `*.`) are the remote
hosts URL transformations may read; without them only paths of the same host.

## URL transformations

`https://<host>/cdn-cgi/image/<options>/<source>`, options comma-separated:
`width`/`w` (or `auto`), `height`/`h`, `dpr`, `fit` (`scale-down` default, `contain`, `cover`,
`crop`, `aspect-crop`, `pad`, `squeeze`, `scale-up`), `gravity`/`g` (`auto`, sides, `0.5x0.3`),
`quality`/`q` (1–100, `high`, `medium-high`, `medium-low`, `low`), `format`/`f` (`auto`,
`avif`, `webp`, `jpeg`, `baseline-jpeg`, `png`, `gif`, `json`), `anim`, `background`, `blur`,
`sharpen`, `brightness`, `contrast`, `gamma`, `saturation`, `rotate`, `flip`, `trim`
(`top;right;bottom;left`), `border=(color=…,width=…)`, `compression=fast`, `metadata`,
`onerror=redirect`.

- Sources: a public path of the same host (fetched through the gateway without the visitor's
  cookies) or an `https://` URL of an allowed origin; `http://` → 9406, other hosts → 9408,
  a `/cdn-cgi/image/` source → 9403.
- Cached on the gateways for the source's `max-age` (1 h without `Cache-Control`; `private` /
  `no-store` sources are not cached and get `Warning: cf-images 299 "cache-control is too
  restrictive"`). `format=auto` → AVIF when accepted, `Vary: Accept`.
- Errors: `Cf-Resized: err=<code>`, body `ERROR <code>: …`; `onerror=redirect` → 307 to the
  source.

## Binding

```ts
const out = await env.IMAGES.input(stream)
  .transform({ width: 800, fit: "cover" })
  .draw(env.IMAGES.input(logo).transform({ width: 100 }), { bottom: 10, right: 10, opacity: 0.8 })
  .output({ format: "image/webp" });
return out.response();                        // also out.image(), out.contentType()
const { format, fileSize, width, height } = await env.IMAGES.info(stream);
```

Every SDK language has it (`images(name)`, `env.Images`, `env.images`, `Env::images`). RPC:
`POST /v1/images/{name}/info` (body: image) and `POST /v1/images/{name}/transform`
(multipart `options`, `image`, `draw-<n>`); errors `images_<code>`, thrown with the numeric
`code`. Runs on the control plane: the installation needs `[hosting.bindings] control`.
Binding results are not cached: set `Cache-Control` yourself.

## Not like Cloudflare

HEIC input → 9520 (AVIF input works); WebP output is lossless (warning when a quality was asked); animations
keep their first frame once changed; metadata is always stripped; `segment`, `zoom`, `upscale`,
URL `draw` → 9401; `text()` → 9432; `gravity=face` = centre. Limits: 100 MB, 100 megapixels,
12,000 px per side, 30 s.
