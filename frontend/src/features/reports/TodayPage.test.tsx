import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi } from "../../test/api";
import { ORG_ID, POS_A, POS_B, organization, ownerPrincipal, posA, posB } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";

useTestCleanup();

const base = `/v1/organizations/${ORG_ID}`;
const posC = { id: "01a20917-af74-7c3a-924c-03b2a856d0e7", organization_id: ORG_ID, name: "Agencia Sur" };
const day = (id: string, point: string, extra: object) => ({
  id,
  point_of_sale_id: point,
  status: "open",
  opened_by: ownerPrincipal.user_id,
  opened_at: "2026-11-23T12:00:00Z",
  closed_by: null,
  closed_at: null,
  total_amount: 0,
  ...extra,
});
const OPEN_DAY = "01a20b10-0000-7000-8000-000000000001";
const now = new Date().toISOString();

describe("TodayPage", () => {
  it("shows each point of sale's day: open, closed today or not opened", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET ${base}`]: { status: 200, body: organization },
      [`GET ${base}/points-of-sale`]: { status: 200, body: [posA, posB, posC] },
      [`GET ${base}/reports/business-days`]: {
        status: 200,
        body: [
          day(OPEN_DAY, POS_A, { total_amount: 9000 }),
          day("01a20b10-0000-7000-8000-000000000002", POS_B, { status: "closed", opened_at: now, closed_at: now, total_amount: 3000 }),
          day("01a20b10-0000-7000-8000-000000000003", POS_B, { status: "closed", closed_at: "2026-01-02T01:00:00Z", total_amount: 7000 }),
        ],
      },
    });
    renderApp("/today");

    expect(await screen.findByRole("heading", { name: /^hoy$/i })).toBeVisible();
    const lima = await screen.findByRole("row", { name: /agencia lima/i });
    expect(lima).toHaveTextContent(/abierto/i);
    expect(lima).toHaveTextContent("S/ 90.00");
    expect(within(lima).getByRole("link", { name: /ver día/i })).toHaveAttribute("href", `/reports/days/${OPEN_DAY}`);
    expect(screen.getByRole("row", { name: /agencia norte/i })).toHaveTextContent(/cerrado/i);
    expect(screen.getByRole("row", { name: /agencia sur/i })).toHaveTextContent(/sin abrir/i);
    expect(screen.getByText("S/ 120.00")).toBeVisible(); // today's total: open and closed today, not older days
  });
});
