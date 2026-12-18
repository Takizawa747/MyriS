import { describe, expect, it } from "vitest";
import { forwardedHeaders, handle, isApiPath, MAX_BODY_BYTES, type Env } from "../src/gateway.ts";
import worker from "../src/index.ts";

const ORIGIN = "https://site.test";

/** A fake VPC service binding that records what it receives. */
function fakeApi(respond: (request: Request) => Response | Promise<Response>) {
  const calls: Request[] = [];
  const binding = {
    fetch: async (input: RequestInfo | URL, init?: RequestInit) => {
      const request = new Request(input, init);
      calls.push(request);
      return respond(request);
    },
  };
  return { env: { MYRIS_API: binding as unknown as Fetcher } satisfies Env, calls };
}

function okApi() {
  return fakeApi(() => Response.json({ status: "ok" }, { headers: { "X-Request-Id": "r1" } }));
}

async function body(response: Response): Promise<unknown> {
  return JSON.parse(await response.text());
}

describe("isApiPath", () => {
  it("matches the API root and paths below it only", () => {
    expect(isApiPath("/myris/api")).toBe(true);
    expect(isApiPath("/myris/api/")).toBe(true);
    expect(isApiPath("/myris/api/v1/health")).toBe(true);
    expect(isApiPath("/myris/apix")).toBe(false);
    expect(isApiPath("/myris/")).toBe(false);
    expect(isApiPath("/myrisapi")).toBe(false);
  });
});

describe("handle", () => {
  it("forwards an API request with its path and query", async () => {
    const { env, calls } = okApi();
    const response = await handle(new Request(`${ORIGIN}/myris/api/v1/health?x=1`), env);

    expect(response.status).toBe(200);
    expect(await body(response)).toEqual({ status: "ok" });
    expect(response.headers.get("X-Request-Id")).toBe("r1");
    expect(calls).toHaveLength(1);
    expect(calls[0]?.url).toBe("http://127.0.0.1/myris/api/v1/health?x=1");
    expect(calls[0]?.method).toBe("GET");
    expect(calls[0]?.redirect).toBe("manual");
  });

  it("is the Worker's fetch handler", async () => {
    const { env, calls } = okApi();
    const response = await worker.fetch(new Request(`${ORIGIN}/myris/api/v1/health`), env);
    expect(response.status).toBe(200);
    expect(calls).toHaveLength(1);
  });

  it("forwards the bare API root", async () => {
    const { env, calls } = okApi();
    await handle(new Request(`${ORIGIN}/myris/api`), env);
    expect(calls[0]?.url).toBe("http://127.0.0.1/myris/api");
  });

  it("answers 404 for paths outside the API without calling it", async () => {
    const { env, calls } = okApi();
    for (const path of ["/myris/apix", "/myris/", "/myris/unknown", "/myris/api/../root"]) {
      const response = await handle(new Request(`${ORIGIN}${path}`), env);
      expect(response.status, path).toBe(404);
      expect(await body(response)).toEqual({ error: "not_found" });
    }
    expect(calls).toHaveLength(0);
  });

  it("drops client addresses, cookies and unknown headers", async () => {
    const { env, calls } = okApi();
    await handle(
      new Request(`${ORIGIN}/myris/api/v1/health`, {
        headers: {
          Accept: "application/json",
          Authorization: "Bearer t",
          "X-Myris-Signature": "sig",
          "CF-Connecting-IP": "203.0.113.7",
          "X-Forwarded-For": "203.0.113.7",
          "X-Real-IP": "203.0.113.7",
          "True-Client-IP": "203.0.113.7",
          "CF-IPCountry": "AZ",
          Cookie: "a=b",
          "User-Agent": "test",
          "X-Request-Id": "client-chosen",
        },
      }),
      env,
    );

    const sent = calls[0]?.headers;
    expect(sent).toBeDefined();
    expect([...sent!.keys()].sort()).toEqual(["accept", "authorization", "x-myris-signature"]);
  });

  it("forwards a request body", async () => {
    const { env, calls } = fakeApi(async (request) => Response.json({ echo: await request.text() }));
    const response = await handle(
      new Request(`${ORIGIN}/myris/api/v1/activate`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: '{"key":"k"}',
      }),
      env,
    );

    expect(await body(response)).toEqual({ echo: '{"key":"k"}' });
    expect(calls[0]?.method).toBe("POST");
    expect(calls[0]?.headers.get("content-type")).toBe("application/json");
  });

  it("refuses a declared body larger than the limit", async () => {
    const { env, calls } = okApi();
    const response = await handle(
      new Request(`${ORIGIN}/myris/api/v1/activate`, {
        method: "POST",
        headers: { "Content-Length": String(MAX_BODY_BYTES + 1) },
      }),
      env,
    );
    expect(response.status).toBe(413);
    expect(await body(response)).toEqual({ error: "too_large" });
    expect(calls).toHaveLength(0);
  });

  it("refuses a body without a declared length that is larger than the limit", async () => {
    const { env, calls } = okApi();
    const chunk = new Uint8Array(16 * 1024);
    let sent = 0;
    const stream = new ReadableStream<Uint8Array>({
      pull(controller) {
        if (sent > MAX_BODY_BYTES * 4) {
          controller.close();
          return;
        }
        sent += chunk.byteLength;
        controller.enqueue(chunk);
      },
    });
    const init = { method: "POST", body: stream, duplex: "half" } as RequestInit;
    const response = await handle(new Request(`${ORIGIN}/myris/api/v1/activate`, init), env);

    expect(response.status).toBe(413);
    expect(calls).toHaveLength(0);
    // Reading stopped soon after the limit instead of draining the whole body.
    expect(sent).toBeLessThanOrEqual(MAX_BODY_BYTES + 2 * chunk.byteLength);
  });

  it("sends an empty body for a POST without one", async () => {
    const { env, calls } = fakeApi(async (request) => Response.json({ length: (await request.arrayBuffer()).byteLength }));
    const response = await handle(new Request(`${ORIGIN}/myris/api/v1/ping`, { method: "POST" }), env);
    expect(await body(response)).toEqual({ length: 0 });
    expect(calls[0]?.method).toBe("POST");
  });

  it("refuses a malformed Content-Length", async () => {
    const { env, calls } = okApi();
    const response = await handle(
      new Request(`${ORIGIN}/myris/api/v1/activate`, { method: "POST", headers: { "Content-Length": "12abc" } }),
      env,
    );
    expect(response.status).toBe(400);
    expect(await body(response)).toEqual({ error: "bad_request" });
    expect(calls).toHaveLength(0);
  });

  it("refuses methods the API does not use", async () => {
    const { env, calls } = okApi();
    const response = await handle(new Request(`${ORIGIN}/myris/api/v1/health`, { method: "PROPFIND" }), env);
    expect(response.status).toBe(405);
    expect(response.headers.get("Allow")).toContain("GET");
    expect(await body(response)).toEqual({ error: "method_not_allowed" });
    expect(calls).toHaveLength(0);
  });

  it("answers 503 when the binding is missing", async () => {
    const response = await handle(new Request(`${ORIGIN}/myris/api/v1/health`), {});
    expect(response.status).toBe(503);
    expect(await body(response)).toEqual({ error: "unavailable" });
  });

  it("answers 503 when the API cannot be reached", async () => {
    const { env } = fakeApi(() => {
      throw new Error("tunnel down");
    });
    const response = await handle(new Request(`${ORIGIN}/myris/api/v1/health`), env);
    expect(response.status).toBe(503);
    expect(await body(response)).toEqual({ error: "unavailable" });
  });

  it("answers 504 when the API does not answer in time", async () => {
    const { env } = fakeApi(() => {
      throw new DOMException("The operation timed out.", "TimeoutError");
    });
    const response = await handle(new Request(`${ORIGIN}/myris/api/v1/health`), env);
    expect(response.status).toBe(504);
    expect(await body(response)).toEqual({ error: "unavailable" });
  });

  it("passes API errors through and never lets a response be cached", async () => {
    const { env } = fakeApi(() =>
      Response.json({ error: "auth_required", request_id: "r2" }, { status: 401, headers: { "Cache-Control": "max-age=60" } }),
    );
    const response = await handle(new Request(`${ORIGIN}/myris/api/v1/devices`), env);
    expect(response.status).toBe(401);
    expect(response.headers.get("Cache-Control")).toBe("no-store");
    expect(await body(response)).toEqual({ error: "auth_required", request_id: "r2" });
  });

  it("does not follow redirects from the API", async () => {
    const { env } = fakeApi(() => new Response(null, { status: 302, headers: { Location: "http://127.0.0.1/elsewhere" } }));
    const response = await handle(new Request(`${ORIGIN}/myris/api/v1/x`), env);
    expect(response.status).toBe(302);
  });

  it("sets the API's security headers on its own errors", async () => {
    const response = await handle(new Request(`${ORIGIN}/myris/api/v1/health`), {});
    expect(response.headers.get("Content-Type")).toBe("application/json");
    expect(response.headers.get("Cache-Control")).toBe("no-store");
    expect(response.headers.get("X-Content-Type-Options")).toBe("nosniff");
    expect(response.headers.get("Content-Security-Policy")).toBe("default-src 'none'; frame-ancestors 'none'");
  });
});

describe("forwardedHeaders", () => {
  it("keeps only the allowed headers", () => {
    const out = forwardedHeaders(new Headers({ "Content-Type": "application/json", Referer: "https://x.test/" }));
    expect([...out.keys()]).toEqual(["content-type"]);
  });
});
