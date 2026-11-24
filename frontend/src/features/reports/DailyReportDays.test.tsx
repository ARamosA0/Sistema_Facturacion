import { screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { mockApi } from "../../test/api";
import { ORG_ID, POS_A, ownerPrincipal, posA, workerPrincipal } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";

useTestCleanup();

const base = `/v1/organizations/${ORG_ID}`;
const DAY1 = "01a20b10-0000-7000-8000-000000000001";
const DAY2 = "01a20b10-0000-7000-8000-000000000002";
const day = (id: string, openedAt: string, closedAt: string | null) => ({
  id,
  point_of_sale_id: POS_A,
  status: closedAt ? "closed" : "open",
  opened_by: workerPrincipal.user_id,
  opened_at: openedAt,
  closed_by: closedAt ? workerPrincipal.user_id : null,
  closed_at: closedAt,
});
const requested = (dayId: string) =>
  vi.mocked(fetch).mock.calls.some(([url]) => String(url).includes(`/reports/daily-sales?business_day_id=${dayId}`));

describe("DailyReportPage business days", () => {
  it("loads the most recent operational day and switches to an older one", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET ${base}/points-of-sale`]: { status: 200, body: [posA] },
      [`GET ${base}/reports/business-days`]: {
        status: 200,
        body: [day(DAY2, "2026-11-24T12:00:00Z", null), day(DAY1, "2026-11-23T12:00:00Z", "2026-11-24T04:00:00Z")],
      },
      [`GET ${base}/reports/daily-sales`]: {
        status: 200,
        body: { business_day_id: DAY2, rows: [], totals: { sales_count: 0, passenger_count: 0, total_amount: 0 } },
      },
    });
    const { user } = renderApp("/reports/daily");

    const select = await screen.findByLabelText(/día operativo/i);
    await waitFor(() => expect(requested(DAY2)).toBe(true));
    expect(screen.getByRole("option", { name: /abierto$/ })).toHaveValue(DAY2);
    expect(screen.getByRole("option", { name: /cerrado$/ })).toHaveValue(DAY1);

    await user.selectOptions(select, DAY1);
    await waitFor(() => expect(requested(DAY1)).toBe(true));
  });

  it("says when the point has no operational day yet", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET ${base}/points-of-sale`]: { status: 200, body: [posA] },
      [`GET ${base}/reports/business-days`]: { status: 200, body: [] },
    });
    renderApp("/reports/daily");

    expect(await screen.findByText("Todavía no hay días operativos.")).toBeVisible();
  });
});
