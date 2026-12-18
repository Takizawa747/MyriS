/**
 * The gateway from the public /myris/api path to myris-api.
 *
 * Static files in public/ are served without running this code. Only
 * requests for /myris/api and /myris/api/* reach it (run_worker_first in
 * wrangler.jsonc). They are passed to myris-api through a Workers VPC
 * service binding, which reaches the server through Cloudflare Tunnel, so
 * the API has no public hostname of its own.
 *
 * The gateway does not authenticate anything: myris-api checks every
 * request itself. The gateway only removes what the API must not see
 * (client addresses, cookies and other headers) and refuses requests that
 * the API would refuse anyway, before they cross the tunnel.
 */

export interface Env {
  /** Workers VPC service binding to myris-api. Added at deploy time. */
  MYRIS_API?: Fetcher;
}

/** Path of the API. Requests below it are forwarded; nothing else is. */
export const API_ROOT = "/myris/api";

/**
 * Largest request body, in bytes, that may be forwarded. The API accepts
 * at most 16 KiB, so a larger body is refused here, whether its length is
 * declared or not.
 */
export const MAX_BODY_BYTES = 64 * 1024;

/** How long to wait for the API to answer, in milliseconds. */
export const UPSTREAM_TIMEOUT_MS = 30_000;

/** Methods the API may use. Anything else is refused with 405. */
export const ALLOWED_METHODS = ["GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"];

/**
 * Request headers that are forwarded, besides those starting with
 * FORWARDED_HEADER_PREFIX. Every other header is dropped, including
 * CF-Connecting-IP, X-Forwarded-For, X-Real-IP, True-Client-IP, Cookie and
 * User-Agent: the API never learns who is calling from where.
 */
const FORWARDED_HEADERS = new Set(["accept", "authorization", "content-type"]);

/** Prefix of MyriS protocol headers, such as request signatures. */
const FORWARDED_HEADER_PREFIX = "x-myris-";

/**
 * Origin of the forwarded request. A VPC service binding always connects to
 * the address and port configured for the service; the host given here only
 * becomes the Host header.
 */
const UPSTREAM_ORIGIN = "http://127.0.0.1";

/** Headers on every response this gateway writes itself, as on the API's. */
const ERROR_HEADERS = {
  "Content-Type": "application/json",
  "Cache-Control": "no-store",
  "X-Content-Type-Options": "nosniff",
  "Content-Security-Policy": "default-src 'none'; frame-ancestors 'none'",
} as const;

/** Handles one request that reached the Worker script. */
export async function handle(request: Request, env: Env): Promise<Response> {
  const url = new URL(request.url);
  if (!isApiPath(url.pathname)) {
    // Static pages never get here; this only answers paths that are
    // neither a file nor the API.
    return errorResponse(404, "not_found");
  }
  if (!ALLOWED_METHODS.includes(request.method)) {
    return errorResponse(405, "method_not_allowed", { Allow: ALLOWED_METHODS.join(", ") });
  }
  const bodyCheck = checkDeclaredLength(request.headers.get("content-length"));
  if (bodyCheck !== null) {
    return bodyCheck;
  }
  if (env.MYRIS_API === undefined) {
    return errorResponse(503, "unavailable");
  }

  let body: Uint8Array | null = null;
  if (request.method !== "GET" && request.method !== "HEAD") {
    // Bodies are small, so they are read whole: that enforces the limit
    // for bodies sent without a Content-Length too.
    body = await readLimited(request.body, MAX_BODY_BYTES);
    if (body === null) {
      return errorResponse(413, "too_large");
    }
  }

  const upstreamRequest = new Request(UPSTREAM_ORIGIN + url.pathname + url.search, {
    method: request.method,
    headers: forwardedHeaders(request.headers),
    body,
    redirect: "manual",
    signal: AbortSignal.timeout(UPSTREAM_TIMEOUT_MS),
  });

  let upstream: Response;
  try {
    upstream = await env.MYRIS_API.fetch(upstreamRequest);
  } catch (err) {
    if (err instanceof Error && err.name === "TimeoutError") {
      return errorResponse(504, "unavailable");
    }
    return errorResponse(503, "unavailable");
  }

  const response = new Response(upstream.body, upstream);
  // The API already sends this; make sure no cache ever keeps an answer.
  response.headers.set("Cache-Control", "no-store");
  return response;
}

/** Reports whether path is the API root or below it ("/myris/apix" is not). */
export function isApiPath(path: string): boolean {
  return path === API_ROOT || path.startsWith(API_ROOT + "/");
}

/**
 * Checks a declared Content-Length: 400 if it is not a number, 413 if it is
 * larger than MAX_BODY_BYTES, null if the request may go on. A request
 * without one is passed on, and the API limits what it reads.
 */
function checkDeclaredLength(contentLength: string | null): Response | null {
  if (contentLength === null) {
    return null;
  }
  if (!/^\d{1,15}$/.test(contentLength)) {
    return errorResponse(400, "bad_request");
  }
  if (Number(contentLength) > MAX_BODY_BYTES) {
    return errorResponse(413, "too_large");
  }
  return null;
}

/**
 * Reads a body of at most limit bytes. Returns null, and stops reading, as
 * soon as the body turns out to be longer.
 */
export async function readLimited(stream: ReadableStream<Uint8Array> | null, limit: number): Promise<Uint8Array | null> {
  if (stream === null) {
    return new Uint8Array(0);
  }
  const reader = stream.getReader();
  const chunks: Uint8Array[] = [];
  let size = 0;
  for (;;) {
    const { done, value } = await reader.read();
    if (done) {
      break;
    }
    size += value.byteLength;
    if (size > limit) {
      await reader.cancel();
      return null;
    }
    chunks.push(value);
  }
  const out = new Uint8Array(size);
  let offset = 0;
  for (const chunk of chunks) {
    out.set(chunk, offset);
    offset += chunk.byteLength;
  }
  return out;
}

/** Returns the subset of headers that may reach the API. */
export function forwardedHeaders(headers: Headers): Headers {
  const out = new Headers();
  for (const [name, value] of headers) {
    if (FORWARDED_HEADERS.has(name) || name.startsWith(FORWARDED_HEADER_PREFIX)) {
      out.set(name, value);
    }
  }
  return out;
}

function errorResponse(status: number, code: string, extraHeaders: Record<string, string> = {}): Response {
  return new Response(JSON.stringify({ error: code }) + "\n", {
    status,
    headers: { ...ERROR_HEADERS, ...extraHeaders },
  });
}
