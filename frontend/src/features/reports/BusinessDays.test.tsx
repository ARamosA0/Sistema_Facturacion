import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi } from "../../test/api";
import { ORG_ID, POS_A, ownerPrincipal, posA } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";
import { worker } from "../workers/fixtures";

useTestCleanup();

const base = `/v1/organizations/${ORG_ID}`;
const DAY_ID = "01a20b10-0000-7000-8000-000000000001";
const X_DOC = "01a20b10-0000-7000-8000-0000000000d1";
const day = {
  id: DAY_ID,
  point_of_sale_id: POS_A,
  status: "open",
  opened_by: worker.id,
  opened_at: "2026-11-23T12:00:00Z",
  closed_by: null,
  closed_at: null,
  total_amount: 13500,
};
const luis = { ...worker, id: "01a20917-b000-7000-8000-0000000000ab", email: "luis@demo.test", first_name: "Luis", last_name: "Rojas", dni: "22222222" };
const register = (id: string, by: string, overrides: object) => ({
  id,
  point_of_sale_id: POS_A,
  business_day_id: DAY_ID,
  opened_by: by,
  opened_at: "2026-11-23T12:30:00Z",
  opening_amount: 0,
  status: "open",
  closed_by: null,
  closed_at: null,
  cash_sales_amount: null,
  expected_amount: null,
  declared_amount: null,
  difference_amount: null,
  sales_count: 0,
  passenger_count: 0,
  total_amount: 0,
  document_id: null,
  ...overrides,
});
const closedX = register("01a20a08-0000-7000-8000-0000000000c1", worker.id, {
  status: "closed",
  closed_by: worker.id,
  closed_at: "2026-11-23T18:00:00Z",
  cash_sales_amount: 4500,
  expected_amount: 4500,
  declared_amount: 4000,
  difference_amount: -500,
  sales_count: 1,
  passenger_count: 1,
  total_amount: 4500,
  document_id: X_DOC,
});
const openX = register("01a20a08-0000-7000-8000-0000000000c2", luis.id, { sales_count: 2, passenger_count: 2, total_amount: 9000 });
const detail = (registers: object[]) => ({
  day,
  cash_sessions: registers,
  z_document_id: null,
  totals: { sales_count: 3, passenger_count: 3, total_amount: 13500 },
});
const lookups = {
  "GET /v1/me": { status: 200, body: ownerPrincipal },
  [`GET ${base}/points-of-sale`]: { status: 200, body: [posA] },
  [`GET ${base}/users`]: { status: 200, body: [worker, luis] },
};

describe("business days of the organization", () => {
  it("lists the days and shows every register of one, open or closed", async () => {
    mockApi({
      ...lookups,
      [`GET ${base}/reports/business-days`]: { status: 200, body: [day] },
      [`GET ${base}/reports/business-days/${DAY_ID}`]: { status: 200, body: detail([closedX, openX]) },
    });
    const { user } = renderApp("/reports/days");

    const row = await screen.findByRole("row", { name: /agencia lima/i });
    expect(row).toHaveTextContent("Abierto");
    expect(row).toHaveTextContent("S/ 135.00");
    await user.click(within(row).getByRole("link", { name: /ver día/i }));

    const ana = await screen.findByRole("row", { name: /ana quispe/i });
    expect(ana).toHaveTextContent("Cerrada");
    expect(ana).toHaveTextContent(/-S\/ 5\.00 \(faltante\)/);
    expect(within(ana).getByRole("link", { name: /pdf del x/i })).toHaveAttribute("href", `${base}/documents/${X_DOC}/download`);
    const luisRow = screen.getByRole("row", { name: /luis rojas/i });
    expect(luisRow).toHaveTextContent("En curso");
    expect(luisRow).toHaveTextContent("S/ 90.00");
    expect(screen.getByRole("link", { name: /ventas del día/i })).toHaveAttribute("href", `/reports/daily?day=${DAY_ID}`);
    expect(screen.queryByRole("link", { name: /pdf del z/i })).toBeNull();
  });

  it("lets the owner close an open register with the cash count and its password", async () => {
    let closed = false;
    const calls = mockApi({
      ...lookups,
      [`GET ${base}/reports/business-days/${DAY_ID}`]: () => ({
        status: 200,
        body: detail([closedX, closed ? { ...openX, status: "closed", closed_by: ownerPrincipal.user_id, closed_at: "2026-11-23T20:00:00Z" } : openX]),
      }),
      [`POST ${base}/cash-sessions/${openX.id}/close`]: () => {
        closed = true;
        return {
          status: 200,
          body: {
            id: openX.id,
            organization_id: ORG_ID,
            point_of_sale_id: POS_A,
            opened_by: luis.id,
            opening_amount: 0,
            currency: "PEN",
            status: "closed",
            opened_at: openX.opened_at,
            closed_at: "2026-11-23T20:00:00Z",
            expected_amount: 9000,
            declared_amount: 9000,
            difference_amount: 0,
          },
        };
      },
    });
    const { user } = renderApp(`/reports/days/${DAY_ID}`);

    const luisRow = await screen.findByRole("row", { name: /luis rojas/i });
    await user.click(within(luisRow).getByRole("button", { name: /cerrar caja/i }));
    const form = screen.getByRole("form", { name: /cerrar la caja de luis rojas/i });
    await user.type(within(form).getByLabelText(/efectivo contado/i), "90");
    await user.type(within(form).getByLabelText(/^contraseña$/i), "owner-password-1");
    await user.click(within(form).getByRole("button", { name: /cerrar caja/i }));

    expect(await screen.findByRole("status")).toHaveTextContent(/caja de luis rojas cerrada/i);
    expect(calls.find((c) => c.method === "POST")?.body).toEqual({ declared_amount: 9000, password: "owner-password-1" });
    expect(await screen.findByText(/cerrada por el propietario/i)).toBeVisible();
  });
});

describe("business days, phase 4 of wave 1.7", () => {
  it("groups the days under their date and shows only their times", async () => {
    const later = { ...day, id: "01a20b10-0000-7000-8000-000000000002", opened_at: "2026-11-24T17:00:00Z", total_amount: 0 };
    mockApi({ ...lookups, [`GET ${base}/reports/business-days`]: { status: 200, body: [later, { ...day, opened_at: "2026-11-23T17:00:00Z" }] } });
    renderApp("/reports/days");

    expect(await screen.findByRole("row", { name: /24 de noviembre/i })).toBeVisible();
    expect(screen.getByRole("row", { name: /23 de noviembre/i })).toBeVisible();
    const [first] = screen.getAllByRole("row", { name: /agencia lima/i });
    expect(first).not.toHaveTextContent("2026"); // the date heads the group; the row keeps the time
  });

  it("titles the day by its point and date, and closes a register in the side panel", async () => {
    mockApi({ ...lookups, [`GET ${base}/reports/business-days/${DAY_ID}`]: { status: 200, body: detail([closedX, openX]) } });
    const { user } = renderApp(`/reports/days/${DAY_ID}`);

    expect(await screen.findByRole("heading", { level: 1, name: /agencia lima · 23 nov/i })).toBeVisible();
    await user.click(within(await screen.findByRole("row", { name: /luis rojas/i })).getByRole("button", { name: /cerrar caja/i }));
    const panel = screen.getByRole("dialog", { name: /cerrar la caja de luis rojas/i });
    expect(within(panel).getByLabelText(/efectivo contado/i)).toHaveFocus();
  });
});
