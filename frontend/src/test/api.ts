import { vi } from "vitest";

export interface MockResponse {
  status: number;
  body?: unknown;
}
type Handler = MockResponse | ((body: unknown, callIndex: number) => MockResponse);

export interface ApiCall {
  method: string;
  path: string;
  body: unknown;
  init: RequestInit | undefined;
}

/**
 * Replaces global fetch with handlers keyed by "METHOD /path". Unhandled
 * requests reject, so a test never silently talks to an unexpected endpoint.
 */
export function mockApi(handlers: Record<string, Handler>): ApiCall[] {
  const calls: ApiCall[] = [];
  const counts = new Map<string, number>();
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = new URL(String(input), "http://localhost");
      const method = (init?.method ?? "GET").toUpperCase();
      const body = typeof init?.body === "string" ? JSON.parse(init.body) : undefined;
      const key = `${method} ${url.pathname}`;
      calls.push({ method, path: url.pathname, body, init });
      const handler = handlers[key];
      if (!handler) throw new Error(`Unhandled request ${key}`);
      const n = counts.get(key) ?? 0;
      counts.set(key, n + 1);
      const res = typeof handler === "function" ? handler(body, n) : handler;
      return new Response(res.status === 204 ? null : JSON.stringify(res.body ?? {}), {
        status: res.status,
        headers: { "Content-Type": "application/json" },
      });
    }),
  );
  return calls;
}

export const unauthenticated: MockResponse = { status: 401, body: { error: "unauthenticated" } };
