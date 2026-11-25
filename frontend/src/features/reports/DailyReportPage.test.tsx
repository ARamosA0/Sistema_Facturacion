import { screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { mockApi } from "../../test/api";
import { ORG_ID, POS_A, POS_B, ownerPrincipal, posA, posB, workerPrincipal } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";

useTestCleanup();

const reportPath = `/v1/organizations/${ORG_ID}/reports/daily-sales`;
// The page reports one business day, chosen from this list.
const days = {
  [`GET /v1/organizations/${ORG_ID}/reports/business-days`]: {
    status: 200,
    body: [
      {
        id: "01a20b10-0000-7000-8000-000000000001",
        point_of_sale_id: POS_A,
        status: "open",
        opened_by: workerPrincipal.user_id,
        opened_at: "2026-11-23T12:00:00Z",
        closed_by: null,
        closed_at: null,
      },
    ],
  },
};
// The worker's report is its own register.
const register = {
  id: "01a20a08-559e-7041-a8d9-3ef1a20bb84f",
  point_of_sale_id: POS_A,
  business_day_id: "01a20b10-0000-7000-8000-000000000001",
  opened_by: workerPrincipal.user_id,
  opened_at: "2026-11-23T12:30:00Z",
  opening_amount: 0,
  status: "open",
  closed_by: null,
  closed_at: null,
  cash_sales_amount: null,
  expected_amount: null,
  declared_amount: null,
  difference_amount: null,
  sales_count: 2,
  passenger_count: 3,
  total_amount: 12000,
  document_id: null,
};
const row = (point: string, destination: string, passengers: number, total: number) => ({
  point_of_sale_id: point,
  route_id: destination === "Ica" ? "01a209f1-1a29-72d5-adb3-e60b01c19755" : "01a209f1-1a29-72d5-adb3-e60b01c19754",
  departure_id: destination === "Ica" ? "01a209f1-1a39-7c2f-92fd-0262b1271803" : "01a209f1-1a39-7c2f-92fd-0262b1271802",
  payment_method: "cash",
  sales_count: 1,
  passenger_count: passengers,
  total_amount: total,
  route_origin: "Lima",
  route_destination: destination,
  departure_at: "2026-11-23T13:30:00Z",
});
const report = (rows: ReturnType<typeof row>[]) => ({
  date: "2026-11-23",
  rows,
  totals: {
    sales_count: rows.length,
    passenger_count: rows.reduce((n, r) => n + r.passenger_count, 0),
    total_amount: rows.reduce((n, r) => n + r.total_amount, 0),
  },
});

describe("DailyReportPage", () => {
  it("shows the worker's day by route and narrows it to one route", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET /v1/organizations/${ORG_ID}/reports/my-cash-session`]: {
        status: 200,
        body: { cash_session: register, ...report([row(POS_A, "Huancayo", 2, 9000), row(POS_A, "Ica", 1, 3000)]) },
      },
    });
    const { user } = renderApp("/reports/daily");

    const totals = await screen.findByRole("row", { name: /totales/i });
    expect(totals).toHaveTextContent("S/ 120.00");
    expect(screen.getByRole("cell", { name: "Lima → Ica" })).toBeVisible();
    expect(screen.queryByLabelText(/punto de venta/i)).toBeNull(); // a worker sees only its point

    await user.selectOptions(screen.getByLabelText(/^ruta$/i), "Lima → Huancayo");
    expect(screen.queryByRole("cell", { name: "Lima → Ica" })).toBeNull();
    expect(within(screen.getByRole("row", { name: /totales/i })).getByText("S/ 90.00")).toBeVisible();
  });

  it("lets the owner filter the organization's day by point of sale", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET /v1/organizations/${ORG_ID}/points-of-sale`]: { status: 200, body: [posA, posB] },
      ...days,
      [`GET ${reportPath}`]: { status: 200, body: report([row(POS_A, "Huancayo", 2, 9000), row(POS_B, "Ica", 1, 3000)]) },
    });
    const { user } = renderApp("/reports/daily");

    expect(await screen.findByRole("cell", { name: "Agencia Norte" })).toBeVisible();
    await user.selectOptions(screen.getByLabelText(/punto de venta/i), "Agencia Norte");
    await waitFor(() =>
      expect(vi.mocked(fetch).mock.calls.some(([url]) => String(url).includes(`point_of_sale_id=${POS_B}`))).toBe(true),
    );
  });
});

describe("owner's daily report figures", () => {
  it("leads the organization's day with what it sold", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET /v1/organizations/${ORG_ID}/points-of-sale`]: { status: 200, body: [posA, posB] },
      ...days,
      [`GET ${reportPath}`]: { status: 200, body: report([row(POS_A, "Huancayo", 2, 9000), row(POS_B, "Ica", 1, 3000)]) },
    });
    renderApp("/reports/daily");

    expect((await screen.findByText("Total vendido")).nextElementSibling).toHaveTextContent("S/ 120.00");
  });
});
