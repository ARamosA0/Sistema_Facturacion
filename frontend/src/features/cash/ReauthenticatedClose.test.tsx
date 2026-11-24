import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi } from "../../test/api";
import { ORG_ID, POS_A, workerPrincipal } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";

useTestCleanup();

const base = `/v1/organizations/${ORG_ID}`;
const DAY_ID = "01a20b10-0000-7000-8000-000000000001";
const day = {
  id: DAY_ID,
  organization_id: ORG_ID,
  point_of_sale_id: POS_A,
  status: "open",
  opened_by: workerPrincipal.user_id,
  opened_at: "2026-11-23T12:00:00Z",
  closed_by: null,
  closed_at: null,
};
const register = {
  id: "01a20a08-559e-7041-a8d9-3ef1a20bb84f",
  organization_id: ORG_ID,
  point_of_sale_id: POS_A,
  opened_by: workerPrincipal.user_id,
  opening_amount: 5000,
  currency: "PEN",
  status: "open",
  opened_at: "2026-11-23T13:00:00Z",
  closed_at: null,
  expected_amount: null,
  declared_amount: null,
  difference_amount: null,
};

describe("closes confirmed with the password", () => {
  it("keeps the session and the register open after a wrong password", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET ${base}/business-days/current`]: { status: 200, body: day },
      [`GET ${base}/cash-sessions/current`]: { status: 200, body: register },
      [`POST ${base}/cash-sessions/${register.id}/close`]: { status: 403, body: { error: "invalid_password" } },
    });
    const { user } = renderApp("/cash");

    await user.type(await screen.findByLabelText(/efectivo contado/i), "50");
    await user.type(screen.getByLabelText(/^contraseña$/i), "not-my-password");
    await user.click(screen.getByRole("button", { name: /cerrar caja/i }));

    expect(await screen.findByRole("alert")).toHaveTextContent("La contraseña no es correcta.");
    expect(screen.getByRole("heading", { name: /caja abierta/i })).toBeVisible();
    expect(screen.getByLabelText(/^contraseña$/i)).toHaveValue(""); // typed again, not reused
    expect(calls.find((c) => c.path.endsWith("/close"))?.body).toEqual({ declared_amount: 5000, password: "not-my-password" });
    expect(screen.queryByRole("button", { name: /ingresar/i })).toBeNull(); // still signed in
  });

  it("asks for the password before the Z close", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET ${base}/business-days/current`]: { status: 200, body: day },
      [`GET ${base}/cash-sessions/current`]: { status: 404, body: { error: "not_found" } },
      [`POST ${base}/business-days/${DAY_ID}/close`]: { status: 403, body: { error: "invalid_password" } },
    });
    const { user } = renderApp("/cash");

    await user.click(await screen.findByRole("button", { name: /cierre z/i }));
    expect(await screen.findByText(/ingresa tu contraseña/i)).toBeVisible();
    expect(calls.some((c) => c.method === "POST")).toBe(false);

    await user.type(screen.getByLabelText(/^contraseña$/i), "my-password-123");
    await user.click(screen.getByRole("button", { name: /cierre z/i }));
    expect(await screen.findByRole("alert")).toHaveTextContent("La contraseña no es correcta.");
    expect(calls.find((c) => c.method === "POST")?.body).toEqual({ password: "my-password-123" });
  });

  // The owner may close a register left open: the worker's page must catch up.
  it("refreshes the register when the owner already closed it", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET ${base}/business-days/current`]: { status: 200, body: day },
      [`GET ${base}/cash-sessions/current`]: (_b, n) =>
        n === 0 ? { status: 200, body: register } : { status: 404, body: { error: "not_found" } },
      [`POST ${base}/cash-sessions/${register.id}/close`]: { status: 409, body: { error: "cash_session_closed" } },
    });
    const { user } = renderApp("/cash");

    await user.type(await screen.findByLabelText(/efectivo contado/i), "50");
    await user.type(screen.getByLabelText(/^contraseña$/i), "my-password-123");
    await user.click(screen.getByRole("button", { name: /cerrar caja/i }));

    expect(await screen.findByRole("button", { name: /abrir caja/i })).toBeVisible();
    expect(screen.getByRole("button", { name: /cierre z/i })).toBeEnabled();
  });
});
