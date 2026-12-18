import { existsSync, readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import { deployConfig, parseConfig } from "../scripts/deploy-config.mjs";

const dir = join(dirname(fileURLToPath(import.meta.url)), "..");
const config = parseConfig(readFileSync(join(dir, "wrangler.jsonc"), "utf8"));
const SERVICE_ID = "6b2c8f0e-1d3a-4b5c-9e7f-a0b1c2d3e4f5";

describe("wrangler.jsonc", () => {
  it("keeps deployment settings out of the repository", () => {
    for (const key of ["route", "routes", "vpc_services", "account_id", "zone_id"]) {
      expect(config, key).not.toHaveProperty(key);
    }
  });

  it("has no address other than the route added at deploy time", () => {
    expect(config.workers_dev).toBe(false);
    expect(config.preview_urls).toBe(false);
  });

  it("stores no invocation logs", () => {
    expect(config.observability).toEqual({ enabled: false });
  });

  it("runs the script only for the API and serves a 404 page otherwise", () => {
    expect(config.assets.run_worker_first).toEqual(["/myris/api", "/myris/api/*"]);
    expect(config.assets.not_found_handling).toBe("404-page");
    expect(config.assets.binding).toBeUndefined();
  });

  it("has the pages it refers to", () => {
    for (const file of ["404.html", "_headers", "myris/index.html", "myris/site.css", "myris/icon.svg"]) {
      expect(existsSync(join(dir, "public", file)), file).toBe(true);
    }
  });
});

describe("deployConfig", () => {
  it("adds the route and the VPC service binding", () => {
    const out = deployConfig(config, "example.com/myris*", SERVICE_ID);
    expect(out.routes).toEqual(["example.com/myris*"]);
    expect(out.vpc_services).toEqual([{ binding: "MYRIS_API", service_id: SERVICE_ID }]);
    expect({ ...out, routes: undefined, vpc_services: undefined }).toEqual({
      ...config,
      routes: undefined,
      vpc_services: undefined,
    });
  });

  it("refuses routes outside /myris", () => {
    for (const route of [undefined, "", "example.com/*", "example.com/myris", "example.com/myris/*", "Example.com/myris*", "*.example.com/myris*", "example.com/myris*/x"]) {
      expect(() => deployConfig(config, route, SERVICE_ID), String(route)).toThrow(/MYRIS_WEB_ROUTE/);
    }
  });

  it("refuses a malformed service ID", () => {
    for (const id of [undefined, "", "not-a-uuid", SERVICE_ID.toUpperCase(), `${SERVICE_ID}0`]) {
      expect(() => deployConfig(config, "example.com/myris*", id), String(id)).toThrow(/MYRIS_API_SERVICE_ID/);
    }
  });

  it("refuses a base config that already sets deployment settings", () => {
    expect(() => deployConfig({ ...config, routes: ["x.com/myris*"] }, "example.com/myris*", SERVICE_ID)).toThrow(/routes/);
  });
});
