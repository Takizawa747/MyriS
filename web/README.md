# myris-web

The public MyriS web pages and the gateway to the MyriS API, as one Cloudflare Worker.

- **Pages:** [`public/`](public/) is served as static files, without running any code.
  [`public/_headers`](public/_headers) sets strict security headers, and unknown paths get the
  404 page.
- **API gateway:** requests for `/myris/api` and below run [`src/gateway.ts`](src/gateway.ts).
  It passes them to `myris-api` through a
  [Workers VPC](https://developers.cloudflare.com/workers-vpc/) service binding, which reaches the
  server through Cloudflare Tunnel, so the API has no public hostname.
  - Only `Accept`, `Authorization`, `Content-Type` and `X-Myris-*` headers are forwarded. Client
    addresses (`CF-Connecting-IP`, `X-Forwarded-For`, ...), cookies and every other header are
    dropped.
  - Bodies over 64 KiB get `413`, unknown methods `405`, and the API has 30 seconds to answer.
    Errors use the API's format: `{"error":"unavailable"}`.
  - Responses are never cached. The gateway does not authenticate anything: `myris-api` checks
    every request itself.
- **Reachable only through its route:** no `workers.dev` address, no preview URLs, and no stored
  invocation logs.

## Develop

Requires Node.js 22.19 or newer.

```sh
npm ci --ignore-scripts
npm run check     # TypeScript
npm test          # Vitest
npx wrangler dev  # http://localhost:8787/myris/
```

Without the binding, API requests answer `503 {"error":"unavailable"}`.

## Deploy

The route and the Workers VPC service ID are deployment settings and are not stored in this
repository. Pass them as environment variables:

```sh
MYRIS_WEB_ROUTE='<host>/myris*' MYRIS_API_SERVICE_ID='<service id>' npm run deploy
```

[`scripts/deploy-config.mjs`](scripts/deploy-config.mjs) checks both values and writes
`wrangler.deploy.jsonc` (ignored by git) from [`wrangler.jsonc`](wrangler.jsonc), and
`wrangler deploy` uses that file. `wrangler.jsonc` allows only whole-line `//` comments.
