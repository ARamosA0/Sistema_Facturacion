import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi } from "../../test/api";
import { ORG_ID, POS_A, workerPrincipal } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";

useTestCleanup();

const base = `/v1/organizations/${ORG_ID}`;
const DAY_ID = "01a20b10-0000-7000-8000-000000000001";
const DOC_ID = "01a20b10-0000-7000-8000-0000000000d0";
const me = { "GET /v1/me": { status: 200, body: workerPrincipal } };
const noRegister = { [`GET ${base}/cash-sessions/current`]: { status: 404, body: { error: "not_found" } } };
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
const shift = (id: string, expected: number, declared: number) => ({
  cash_session_id: id,
  business_day_id: DAY_ID,
  point_of_sale_id: POS_A,
  opened_by: workerPrincipal.user_id,
  opened_at: "2026-11-23T12:00:00Z",
  closed_at: "2026-11-23T20:00:00Z",
  opening_amount: 0,
  cash_sales_amount: expected,
  expected_amount: expected,
  declared_amount: declared,
  difference_amount: declared - expected,
  sales_count: 1,
  passenger_count: 1,
  currency: "PEN",
});
const z = {
  business_day_id: DAY_ID,
  point_of_sale_id: POS_A,
  opened_by: workerPrincipal.user_id,
  opened_at: "2026-11-23T12:00:00Z",
  closed_by: workerPrincipal.user_id,
  closed_at: "2026-11-24T05:00:00Z",
  shifts: [shift("01a20b10-0000-7000-8000-0000000000a1", 14000, 13500), shift("01a20b10-0000-7000-8000-0000000000a2", 4500, 4500)],
  cash_sales_amount: 18500,
  expected_amount: 18500,
  declared_amount: 18000,
  difference_amount: -500,
  sales_count: 2,
  passenger_count: 3,
  currency: "PEN",
};

describe("CashPage business day", () => {
  it("asks to open the day before the register can open", async () => {
    const calls = mockApi({
      ...me,
      ...noRegister,
      [`GET ${base}/business-days/current`]: { status: 404, body: { error: "not_found" } },
      [`POST ${base}/business-days`]: { status: 201, body: day },
    });
    const { user } = renderApp("/cash");

    const openDay = await screen.findByRole("button", { name: /abrir día/i });
    expect(screen.queryByLabelText(/monto inicial/i)).toBeNull();
    await user.click(openDay);
    expect(await screen.findByLabelText(/monto inicial/i)).toBeVisible();
    expect(screen.getByRole("button", { name: /cierre z/i })).toBeEnabled();
    expect(calls.some((c) => c.method === "POST" && c.path === `${base}/business-days`)).toBe(true);
  });

  it("disables the Z close while a register is open", async () => {
    mockApi({
      ...me,
      [`GET ${base}/business-days/current`]: { status: 200, body: day },
      [`GET ${base}/cash-sessions/current`]: {
        status: 200,
        body: {
          id: "01a20b10-0000-7000-8000-0000000000a1",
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
          business_day_id: DAY_ID,
        },
      },
    });
    renderApp("/cash");

    expect(await screen.findByText(/caja abierta/i)).toBeVisible();
    expect(screen.getByRole("button", { name: /cierre z/i })).toBeDisabled();
  });

  it("closes the day with a Z and links its PDF once generated", async () => {
    mockApi({
      ...me,
      ...noRegister,
      [`GET ${base}/business-days/current`]: { status: 200, body: day },
      [`POST ${base}/business-days/${DAY_ID}/close`]: { status: 200, body: z },
      [`GET ${base}/business-days/${DAY_ID}/report`]: (_body, n) => ({
        status: 200,
        body: n === 0 ? { status: "pending", document_id: null } : { status: "ready", document_id: DOC_ID },
      }),
    });
    const { user } = renderApp("/cash");

    await user.type(await screen.findByLabelText(/^contraseña$/i), "worker-password-1");
    await user.click(await screen.findByRole("button", { name: /cierre z/i }));
    const summary = await screen.findByRole("region", { name: /cierre z/i });
    expect(summary).toHaveTextContent("Turnos: 2");
    expect(summary).toHaveTextContent("Ventas: 2 (3 pasajeros)");
    expect(summary).toHaveTextContent("Efectivo esperado: S/ 185.00");
    expect(summary).toHaveTextContent("Efectivo declarado: S/ 180.00");
    expect(summary).toHaveTextContent(/-S\/ 5\.00 \(faltante\)/);
    expect(within(summary).getByText(/generando el reporte z/i)).toBeVisible();
    const link = await within(summary).findByRole("link", { name: /descargar reporte z/i }, { timeout: 4000 });
    expect(link).toHaveAttribute("href", `${base}/documents/${DOC_ID}/download`);
    expect(screen.getByRole("button", { name: /abrir día/i })).toBeVisible(); // the next day can open
  });

  // Any worker of the point may close the day: a stale page must catch up instead of getting stuck.
  it("refreshes the day when another worker already closed it", async () => {
    mockApi({
      ...me,
      ...noRegister,
      [`GET ${base}/business-days/current`]: (_body, n) =>
        n === 0 ? { status: 200, body: day } : { status: 404, body: { error: "not_found" } },
      [`POST ${base}/business-days/${DAY_ID}/close`]: { status: 409, body: { error: "business_day_closed" } },
    });
    const { user } = renderApp("/cash");

    await user.type(await screen.findByLabelText(/^contraseña$/i), "worker-password-1");
    await user.click(await screen.findByRole("button", { name: /cierre z/i }));
    expect(await screen.findByRole("button", { name: /abrir día/i })).toBeVisible();
  });

  it("refreshes the day when opening a register finds it closed", async () => {
    mockApi({
      ...me,
      ...noRegister,
      [`GET ${base}/business-days/current`]: (_body, n) =>
        n === 0 ? { status: 200, body: day } : { status: 404, body: { error: "not_found" } },
      [`POST ${base}/cash-sessions`]: { status: 409, body: { error: "business_day_not_open" } },
    });
    const { user } = renderApp("/cash");

    await user.type(await screen.findByLabelText(/monto inicial/i), "50");
    await user.click(screen.getByRole("button", { name: /abrir caja/i }));
    expect(await screen.findByRole("button", { name: /abrir día/i })).toBeVisible();
  });
});
