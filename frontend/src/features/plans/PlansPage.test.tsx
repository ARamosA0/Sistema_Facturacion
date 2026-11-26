import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi } from "../../test/api";
import { adminPrincipal } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";

useTestCleanup();

const basic = {
  id: "11111111-1111-4111-8111-111111111111",
  name: "Básico",
  price_amount: 9900,
  currency: "PEN",
  max_points_of_sale: 2,
  active: true,
  created_at: "2026-11-20T15:00:00Z",
};

describe("PlansPage", () => {
  it("creates a plan with its monthly price and limit of points of sale", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: adminPrincipal },
      "GET /v1/subscription-plans": (_b: unknown, n: number) => ({ status: 200, body: n === 0 ? [] : [basic] }),
      "POST /v1/subscription-plans": { status: 201, body: basic },
    });
    const { user } = renderApp("/plans");

    await user.click(await screen.findByRole("button", { name: /nuevo plan/i }));
    const panel = screen.getByRole("dialog", { name: /nuevo plan/i });
    await user.type(within(panel).getByLabelText(/^nombre$/i), "Básico");
    await user.type(within(panel).getByLabelText(/precio mensual/i), "99");
    await user.type(within(panel).getByLabelText(/máximo de puntos de venta/i), "2");
    await user.click(within(panel).getByRole("button", { name: /crear plan/i }));

    expect(await screen.findByRole("row", { name: /básico/i })).toHaveTextContent(/S\/ 99\.00.*2/);
    expect(calls.find((c) => c.method === "POST")?.body).toEqual({ name: "Básico", price_amount: 9900, max_points_of_sale: 2 });
  });

  it("leaves the limit empty for a plan without one and retires a plan", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: adminPrincipal },
      "GET /v1/subscription-plans": { status: 200, body: [basic] },
      "POST /v1/subscription-plans": { status: 201, body: { ...basic, max_points_of_sale: null } },
      [`PATCH /v1/subscription-plans/${basic.id}`]: { status: 200, body: { ...basic, active: false } },
    });
    const { user } = renderApp("/plans");

    await user.click(within(await screen.findByRole("row", { name: /básico/i })).getByRole("button", { name: /retirar/i }));
    expect(calls.find((c) => c.method === "PATCH")?.body).toEqual({ active: false });

    await user.click(screen.getByRole("button", { name: /nuevo plan/i }));
    const panel = screen.getByRole("dialog", { name: /nuevo plan/i });
    await user.type(within(panel).getByLabelText(/^nombre$/i), "Libre");
    await user.type(within(panel).getByLabelText(/precio mensual/i), "199.90");
    await user.click(within(panel).getByRole("button", { name: /crear plan/i }));
    await screen.findByRole("row", { name: /básico/i });
    expect(calls.find((c) => c.method === "POST")?.body).toEqual({ name: "Libre", price_amount: 19990, max_points_of_sale: null });
  });
});
