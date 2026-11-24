import { screen, waitFor } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi, unauthenticated } from "../../test/api";
import { ORG_ID, POS_A, ownerPrincipal, posA, workerPrincipal } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";

useTestCleanup();

describe("route guards", () => {
  it("sends unauthenticated visitors of protected routes to sign-in", async () => {
    mockApi({ "GET /v1/me": unauthenticated });
    const { router } = renderApp("/workers");

    expect(await screen.findByRole("heading", { name: /iniciar sesión/i })).toBeVisible();
    expect(router.state.location.pathname).toBe("/sign-in");
  });

  it("keeps workers out of owner routes and hides owner navigation", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET /v1/organizations/${ORG_ID}/points-of-sale/${POS_A}`]: { status: 200, body: posA },
    });
    const { router } = renderApp("/workers");

    expect(await screen.findByRole("heading", { name: /^vender pasajes$/i })).toBeVisible();
    expect(router.state.location.pathname).toBe("/sales");
    for (const name of [/^organización$/i, /^puntos de venta$/i, /^trabajadores$/i, /^organizaciones$/i]) {
      expect(screen.queryByRole("link", { name })).toBeNull();
    }
  });

  it("returns to sign-in when the server rejects the session", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET /v1/organizations/${ORG_ID}`]: unauthenticated,
    });
    const { router } = renderApp("/organization");

    expect(await screen.findByRole("heading", { name: /iniciar sesión/i })).toBeVisible();
    expect(router.state.location.pathname).toBe("/sign-in");
  });

  it("signs out and returns to sign-in", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET /v1/organizations/${ORG_ID}`]: { status: 200, body: { id: ORG_ID, legal_name: "Demo", tax_id: null } },
      "POST /v1/auth/sign-out": { status: 204 },
    });
    const { router, user } = renderApp("/organization");

    await user.click(await screen.findByRole("button", { name: /cerrar sesión/i }));

    expect(await screen.findByRole("heading", { name: /iniciar sesión/i })).toBeVisible();
    await waitFor(() => expect(router.state.location.pathname).toBe("/sign-in"));
    expect(calls.some((c) => c.method === "POST" && c.path === "/v1/auth/sign-out")).toBe(true);
  });
});
