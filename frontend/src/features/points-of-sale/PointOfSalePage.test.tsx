import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi } from "../../test/api";
import { ORG_ID, POS_A, ownerPrincipal, posA } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";
import { worker } from "../workers/fixtures";

useTestCleanup();

const base = `/v1/organizations/${ORG_ID}`;

describe("PointOfSalePage", () => {
  it("lists the workers of a point of sale and opens their detail", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET ${base}/points-of-sale/${POS_A}`]: { status: 200, body: posA },
      [`GET ${base}/points-of-sale`]: { status: 200, body: [posA] },
      [`GET ${base}/users`]: { status: 200, body: [worker, { ...worker, id: "01a20917-b000-7000-8000-0000000000ab", email: "old@demo.test", first_name: null, last_name: null, dni: null, status: "inactive", deactivated_at: "2026-11-20T15:00:00Z" }] },
      [`GET ${base}/users/${worker.id}`]: { status: 200, body: { ...worker, has_open_cash_session: false } },
    });
    const { user, router } = renderApp(`/points-of-sale/${POS_A}`);

    expect(await screen.findByRole("heading", { name: "Agencia Lima" })).toBeVisible();
    const row = screen.getByRole("row", { name: /ana quispe/i });
    expect(row).toHaveTextContent("12345678");
    expect(row).toHaveTextContent("ana@demo.test");
    expect(row).toHaveTextContent("Activo");
    expect(screen.getByRole("row", { name: /old@demo\.test/i })).toHaveTextContent("Inactivo");

    await user.click(screen.getByRole("link", { name: /ana quispe/i }));
    expect(await screen.findByRole("heading", { name: /ana quispe/i })).toBeVisible();
    expect(router.state.location.pathname).toBe(`/workers/${worker.id}`);
  });
});
