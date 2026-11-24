import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi } from "../../test/api";
import { ORG_ID, POS_A, adminPrincipal, posA } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";

useTestCleanup();

const base = `/v1/organizations/${ORG_ID}`;
const day = {
  id: "01a20b10-0000-7000-8000-000000000001",
  point_of_sale_id: POS_A,
  status: "closed",
  opened_by: "01a20917-b000-7000-8000-0000000000aa",
  opened_at: "2026-11-23T12:00:00Z",
  closed_by: "01a20917-b000-7000-8000-0000000000aa",
  closed_at: "2026-11-24T04:00:00Z",
  total_amount: 13500,
};

describe("ReauthenticateGate", () => {
  it("asks the admin for the password before showing an organization's days, then shows them", async () => {
    let confirmed = false;
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: adminPrincipal },
      [`GET ${base}/points-of-sale`]: { status: 200, body: [posA] },
      [`GET ${base}/reports/business-days`]: () =>
        confirmed ? { status: 200, body: [day] } : { status: 403, body: { error: "reauthentication_required" } },
      "POST /v1/auth/reauthenticate": (body) => {
        confirmed = (body as { password: string }).password === "admin-password-1";
        return confirmed ? { status: 204 } : { status: 403, body: { error: "invalid_password" } };
      },
    });
    const { user } = renderApp(`/organizations/${ORG_ID}/reports/days`);

    expect(await screen.findByText(/confirma tu contraseña/i)).toBeVisible();
    await user.type(screen.getByLabelText(/^contraseña$/i), "wrong-password");
    await user.click(screen.getByRole("button", { name: /confirmar/i }));
    expect(await screen.findByRole("alert")).toHaveTextContent("La contraseña no es correcta.");

    await user.type(screen.getByLabelText(/^contraseña$/i), "admin-password-1");
    await user.click(screen.getByRole("button", { name: /confirmar/i }));
    const row = await screen.findByRole("row", { name: /agencia lima/i });
    expect(row).toHaveTextContent("S/ 135.00");
    expect(calls.filter((c) => c.path === "/v1/auth/reauthenticate")).toHaveLength(2);
  });
});
