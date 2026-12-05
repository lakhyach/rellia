import type { IncomingMessage, ServerResponse } from "node:http";

type VercelRequest = IncomingMessage & {
  query?: Record<string, string | string[] | undefined>;
};

const MAX_BODY_BYTES = 1024 * 1024;

export const config = { api: { bodyParser: false } };

export default async function handler(
  req: VercelRequest,
  res: ServerResponse,
): Promise<void> {
  if (req.method !== "GET" && req.method !== "POST") {
    res.setHeader("Allow", "GET, POST");
    res.statusCode = 405;
    res.end();
    return;
  }

  const incoming = new URL(req.url ?? "/", "https://vercel.invalid");
  const rawPath = req.query?.path;
  const queryPath = Array.isArray(rawPath) ? rawPath.join("/") : rawPath;
  const urlPath = incoming.pathname.replace(/^\/api\/?/, "");
  // Vercel's explicit /api/v1/:path* rewrite dispatches to the nested
  // /api/v1/[...path] function and exposes only the wildcard suffix in query.
  // Direct catch-all requests retain the full path in req.url.
  const routedPath = queryPath
    ? queryPath.startsWith("v1/") ? queryPath : `v1/${queryPath}`
    : urlPath;
  const path = routedPath.replace(/^\/+/, "");
  if (!path || !(path === "healthz" || path === "readyz" || path === "metrics" || path.startsWith("v1/"))) {
    res.statusCode = 404;
    res.end();
    return;
  }

  const configuredOrigin = process.env.RELLIA_API_ORIGIN ?? process.env.FATHOM_API_ORIGIN;
  let origin: URL;
  try {
    if (!configuredOrigin) throw new Error("missing origin");
    origin = new URL(configuredOrigin);
    if (origin.protocol !== "https:" || origin.username || origin.password || origin.pathname !== "/" || origin.search || origin.hash) {
      throw new Error("invalid origin");
    }
  } catch {
    res.statusCode = 503;
    res.end("API proxy is not configured");
    return;
  }

  const target = new URL(`/${path}`, origin);
  incoming.searchParams.forEach((value, key) => target.searchParams.append(key, value));

  try {
    const chunks: Buffer[] = [];
    let size = 0;
    for await (const chunk of req) {
      const bytes = Buffer.isBuffer(chunk) ? chunk : Buffer.from(chunk);
      size += bytes.length;
      if (size > MAX_BODY_BYTES) {
        res.statusCode = 413;
        res.end("Request body too large");
        return;
      }
      chunks.push(bytes);
    }

    const headers = new Headers({ Accept: req.headers.accept ?? "application/json" });
    const authorization = req.headers.authorization;
    if (authorization) headers.set("Authorization", authorization);
    for (const name of ["x-rellia-sandbox-token", "idempotency-key"]) {
      const value = req.headers[name];
      if (typeof value === "string") headers.set(name, value);
    }
    const contentType = req.headers["content-type"];
    if (contentType) headers.set("Content-Type", contentType);

    const body = Buffer.concat(chunks);
    const upstream = await fetch(target, {
      method: req.method,
      headers,
      body: body.length ? body : undefined,
      signal: AbortSignal.timeout(25_000),
    });

    res.statusCode = upstream.status;
    for (const name of ["content-type", "retry-after", "x-request-id", "cache-control"]) {
      const value = upstream.headers.get(name);
      if (value) res.setHeader(name, value);
    }
    res.setHeader("Cache-Control", "no-store");
    res.end(Buffer.from(await upstream.arrayBuffer()));
  } catch {
    res.statusCode = 502;
    res.setHeader("Content-Type", "application/problem+json");
    res.setHeader("Cache-Control", "no-store");
    res.end(JSON.stringify({ title: "API unavailable", status: 502, code: "UPSTREAM_UNAVAILABLE" }));
  }
}
