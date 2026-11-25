import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi } from "../../test/api";
import { ORG_ID, POS_A, workerPrincipal } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";

useTestCleanup();

const base = `/v1/organizations/${ORG_ID}`;
const register = {
  id: "01a20a08-559e-7041-a8d9-3ef1a20bb84f",
  point_of_sale_id: POS_A,
  business_day_id: "01a20b10-0000-7000-8000-000000000001",
  opened_by: workerPrincipal.user_id,
  opened_at: "2026-11-23T13:00:00Z",
  opening_amount: 5000,
  status: "open",
  closed_by: null,
  closed_at: null,
  cash_sales_amount: null,
  expected_amount: null,
  declared_amount: null,
  difference_amount: null,
  sales_count: 1,
  passenger_count: 2,
  total_amount: 9000,
  document_id: null,
};
const row = {
  point_of_sale_id: POS_A,
  route_id: "01a209f1-1a29-72d5-adb3-e60b01c19754",
  departure_id: "01a209f1-1a39-7c2f-92fd-0262b1271802",
  payment_method: "cash",
  sales_count: 1,
  passenger_count: 2,
  total_amount: 9000,
  route_origin: "Lima",
  route_destination: "Huancayo",
  departure_at: "2026-11-23T15:30:00Z",
};

describe("worker's daily report", () => {
  it("shows only the worker's own register", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET ${base}/reports/my-cash-session`]: {
        status: 200,
        body: { cash_session: register, rows: [row], totals: { sales_count: 1, passenger_count: 2, total_amount: 9000 } },
      },
    });
    renderApp("/reports/daily");

    expect(await screen.findByText(/tu caja está abierta desde/i)).toBeVisible();
    expect(screen.getByRole("cell", { name: "Lima → Huancayo" })).toBeVisible();
    expect(screen.getByRole("row", { name: /totales/i })).toHaveTextContent("S/ 90.00");
    expect(screen.queryByLabelText(/día operativo/i)).toBeNull();
    expect(calls.some((c) => c.path.includes("/reports/business-days") || c.path.includes("/daily-sales"))).toBe(false);
  });

  it("says when the worker never opened a register", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET ${base}/reports/my-cash-session`]: {
        status: 200,
        body: { cash_session: null, rows: [], totals: { sales_count: 0, passenger_count: 0, total_amount: 0 } },
      },
    });
    renderApp("/reports/daily");

    expect(await screen.findByText("Todavía no abriste una caja.")).toBeVisible();
  });
});

describe("worker's daily report figures", () => {
  it("leads with what the register sold", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET ${base}/reports/my-cash-session`]: {
        status: 200,
        body: { cash_session: register, rows: [row], totals: { sales_count: 1, passenger_count: 2, total_amount: 9000 } },
      },
    });
    renderApp("/reports/daily");

    expect((await screen.findByText("Total vendido")).nextElementSibling).toHaveTextContent("S/ 90.00");
    expect(screen.getByText("1 (2 pasajeros)")).toBeVisible();
  });
});

describe("worker's daily report with digital sales", () => {
  it("reads a Yape/Plin row next to the cash ones", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET ${base}/reports/my-cash-session`]: {
        status: 200,
        body: {
          cash_session: register,
          rows: [row, { ...row, payment_method: "yape_plin" }],
          totals: { sales_count: 2, passenger_count: 4, total_amount: 18000 },
        },
      },
    });
    renderApp("/reports/daily");

    expect(await screen.findByRole("cell", { name: "Yape/Plin" })).toBeVisible();
    expect(screen.getByRole("cell", { name: "Efectivo" })).toBeVisible();
  });
});
