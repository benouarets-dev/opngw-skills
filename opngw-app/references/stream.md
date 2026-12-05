# Stream on opngw (ADR-0131)

Cloudflare Stream's API, video fields, uploads, playback, signed URLs and webhook; the `stream`
and `media` Workers bindings.

## Enable in code

```text
resources:
  stream: { kind: stream, binding: STREAM }   # the tenant's video library
  media: { kind: media, binding: MEDIA }      # Media Transformations
```

Wrangler's `stream = { binding }` and `media = { binding }` become these resources.

## REST API

Base `https://<console>/api/v1/tenants/<tenant>/stream` or Cloudflare's form
`https://<console>/client/v4/accounts/<tenant>/stream` (token scopes `stream:read`,
`stream:write`, or `config:*`). Envelope `{result, success, errors, messages}`; codes 10000,
10005, 10006, 10011, 10014.

- `GET /stream` (`limit`, `after`/`before`, `status`, `creator`, `search`, `asc`; `total`, `range`)
- `POST /stream` multipart `file` (200 MB) or tus (`Tus-Resumable: 1.0.0`, `Upload-Length`,
  `Upload-Metadata`; `201` + `Location` + `stream-media-id`; chunks equal, ≥ 5 MiB, multiples
  of 256 KiB but the last)
- `POST /stream/copy {input}`, `POST /stream/direct_upload {maxDurationSeconds}` →
  `{uploadURL, uid}` (one multipart POST of `file`, no credential, any origin),
  `POST /stream/clip`
- `GET|POST|DELETE /stream/<uid>`, `POST /stream/<uid>/token`, `…/downloads`, `…/captions`
- `GET|POST|DELETE /stream/keys`, `GET|PUT|DELETE /stream/webhook`, `…/watermarks`

States: `pendingupload`, `downloading`, `queued`, `inprogress`, `ready`, `error`
(`errorReasonCode` as Cloudflare's). Transcoding: ffmpeg containers on runners, H.264/AAC
240p–1080p, HLS and DASH over shared fMP4 segments, a thumbnail.

## Playback

`https://<stream host>/<uid or token>/manifest/video.m3u8` (`.mpd`), `/thumbnails/thumbnail.jpg`
(`width`, `height`, `fit`), `/iframe`, `/watch`, `/downloads/default.mp4`. Without a Stream host:
`https://<console>/api/v1/stream/play/…`. `requireSignedURLs` videos need a token: from
`POST …/token` (managed key) or an RS256 JWT signed with a key of `POST /stream/keys`
(`kid`; claims `sub`, `kid`, `exp` ≤ 24 h, `nbf`, `downloadable`, ≤ 5 `accessRules`).
`allowedOrigins` limits playing sites.

## Webhook

`PUT /stream/webhook {notificationUrl}` → secret; on ready/error the video is posted with
`Webhook-Signature: time=<t>,sig1=<hex HMAC-SHA256("<t>.<body>")>`.

## Bindings

`env.STREAM`: `upload(url, params)`, `createDirectUpload(params)`, `clip(id, {…})`,
`videos.list()`, `video(id).details()/update()/delete()/generateToken()`, `.downloads`,
`.captions` (upload WebVTT; `generate` refused), `watermarks` (image upload); `StreamError`
subclasses. `env.MEDIA.input(stream).transform({width, height, fit}).output({mode: video | frame |
spritesheet | audio, time, duration, imageCount, format, audio})` → `response()`, `media()`,
`contentType()`; 100 MB input, 10–2000 px; `MediaError`. Every SDK language; dev runtimes answer
`unsupported_in_dev`.

## Differences from Cloudflare

No generated captions, live inputs, audio tracks, analytics or `/cdn-cgi/media/` URLs; watermarks
from uploaded images only; thumbnails from the stored frame.
