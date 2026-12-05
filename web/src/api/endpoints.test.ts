import { afterEach, describe, expect, it, vi } from "vitest";

import { RelliaClient } from "./client";
import { Endpoints } from "./endpoints";

describe("authenticated account metrics", () => {
  afterEach(() => vi.restoreAllMocks());

  it("sends the signed-in token to the tenant-scoped metrics endpoint", async () => {
    const fetchSpy = vi
      .spyOn(globalThis, "fetch")
      .mockResolvedValue(new Response("# HELP rellia_workflows_total\n"));
    const api = new Endpoints(
      new RelliaClient({ getToken: async () => "workspace-access-token" }),
    );

    await expect(api.metrics()).resolves.toContain("rellia_workflows_total");
    expect(fetchSpy).toHaveBeenCalledOnce();
    const [url, init] = fetchSpy.mock.calls[0];
    expect(url).toBe("/api/metrics");
    expect(new Headers(init?.headers).get("Authorization")).toBe(
      "Bearer workspace-access-token",
    );
  });
});
