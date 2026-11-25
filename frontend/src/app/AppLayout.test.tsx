import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi } from "../test/api";
import { ORG_ID, POS_A, organization, ownerPrincipal, posA, workerPrincipal } from "../test/fixtures";
import { renderApp, useTestCleanup } from "../test/render";

useTestCleanup();

const base = `/v1/organizations/${ORG_ID}`;
const session = {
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
const noRegister = { cash_session: null, rows: [], totals: { sales_count: 0, passenger_count: 0, total_amount: 0 } };

describe("AppLayout", () => {
  it("shows the worker's point of sale and whether its register is open on every page", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET ${base}/points-of-sale/${POS_A}`]: { status: 200, body: posA },
      [`GET ${base}/cash-sessions/current`]: { status: 200, body: session },
      [`GET ${base}/reports/my-cash-session`]: { status: 200, body: noRegister },
    });
    renderApp("/reports/daily");

    const bar = await screen.findByRole("banner");
    expect(await within(bar).findByText("Agencia Lima")).toBeVisible();
    await within(bar).findByText(/abierta/);
    expect(bar).toHaveTextContent(/caja abierta desde/i);
  });

  it("says when the worker's register is closed", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET ${base}/points-of-sale/${POS_A}`]: { status: 200, body: posA },
      [`GET ${base}/cash-sessions/current`]: { status: 404, body: { error: "not_found" } },
      [`GET ${base}/reports/my-cash-session`]: { status: 200, body: noRegister },
    });
    renderApp("/reports/daily");

    const bar = await screen.findByRole("banner");
    await within(bar).findByText(/cerrada/);
    expect(bar).toHaveTextContent(/caja cerrada/i);
  });

  it("names the owner's organization in the side bar", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET ${base}`]: { status: 200, body: organization },
      [`GET ${base}/routes`]: { status: 200, body: [] },
    });
    renderApp("/routes");

    expect(await within(await screen.findByRole("banner")).findByText("Transportes Demo SAC")).toBeVisible();
  });
});
