import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi } from "../../test/api";
import { ORG_ID, POS_A, workerPrincipal } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";

useTestCleanup();

const base = `/v1/organizations/${ORG_ID}`;
const open = {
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
const closed = {
  ...open,
  status: "closed",
  closed_at: "2026-11-23T22:00:00Z",
  expected_amount: 14000,
  declared_amount: 13500,
  difference_amount: -500,
};
const DOC_ID = "01a20a48-d062-71e8-a054-14a7f72982e6";
// Registers open inside the point's open business day.
const day = {
  id: "01a20b10-0000-7000-8000-000000000001",
  organization_id: ORG_ID,
  point_of_sale_id: POS_A,
  status: "open",
  opened_by: workerPrincipal.user_id,
  opened_at: "2026-11-23T12:00:00Z",
  closed_by: null,
  closed_at: null,
};

describe("CashPage", () => {
  it("opens the register, closes it with the cash count and links the PDF once generated", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET ${base}/business-days/current`]: { status: 200, body: day },
      [`GET ${base}/cash-sessions/current`]: { status: 404, body: { error: "not_found" } },
      [`POST ${base}/cash-sessions`]: { status: 201, body: open },
      [`POST ${base}/cash-sessions/${open.id}/close`]: { status: 200, body: closed },
      [`GET ${base}/cash-sessions/${open.id}/report`]: (_body, n) => ({
        status: 200,
        body: n === 0 ? { status: "pending", document_id: null } : { status: "ready", document_id: DOC_ID },
      }),
    });
    const { user } = renderApp("/cash");

    await user.type(await screen.findByLabelText(/monto inicial/i), "50");
    await user.click(screen.getByRole("button", { name: /abrir caja/i }));
    expect(await screen.findByText(/caja abierta/i)).toBeVisible();
    expect(calls.find((c) => c.path.endsWith("/cash-sessions"))?.body).toEqual({ opening_amount: 5000 });

    await user.type(screen.getByLabelText(/efectivo contado/i), "135");
    await user.type(screen.getByLabelText(/^contraseña$/i), "worker-password-1");
    await user.click(screen.getByRole("button", { name: /cerrar caja/i }));
    const summary = await screen.findByRole("region", { name: /cierre de caja/i });
    expect(summary).toHaveTextContent("S/ 140.00");
    expect(summary).toHaveTextContent("S/ 135.00");
    expect(summary).toHaveTextContent(/-S\/ 5\.00 \(faltante\)/);
    expect(calls.find((c) => c.path.endsWith("/close"))?.body).toEqual({ declared_amount: 13500, password: "worker-password-1" });

    expect(screen.getByText(/generando el documento/i)).toBeVisible();
    const link = await screen.findByRole("link", { name: /descargar cierre/i }, { timeout: 4000 });
    expect(link).toHaveAttribute("href", `${base}/documents/${DOC_ID}/download`);
    expect(screen.getByRole("button", { name: /abrir caja/i })).toBeVisible(); // the register can open again
  });
});

describe("CashPage order", () => {
  it("puts the open register before the day's Z and leads back to selling", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET ${base}/business-days/current`]: { status: 200, body: day },
      [`GET ${base}/cash-sessions/current`]: { status: 200, body: open },
    });
    renderApp("/cash");

    const x = await screen.findByRole("button", { name: /cerrar caja/i });
    const z = screen.getByRole("button", { name: /cierre z/i });
    expect(x.compareDocumentPosition(z) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy(); // X first: it closes the shift
    expect(screen.getByRole("link", { name: /ir a vender/i })).toHaveAttribute("href", "/sales");
  });
});

describe("CashPage with Yape/Plin sales", () => {
  it("shows the Yape/Plin sales apart from the cash in the X stub", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET ${base}/business-days/current`]: { status: 200, body: day },
      [`GET ${base}/cash-sessions/current`]: { status: 200, body: open },
      [`POST ${base}/cash-sessions/${open.id}/close`]: { status: 200, body: { ...closed, digital_sales_amount: 9000 } },
      [`GET ${base}/cash-sessions/${open.id}/report`]: { status: 200, body: { status: "pending", document_id: null } },
    });
    const { user } = renderApp("/cash");

    await user.type(await screen.findByLabelText(/efectivo contado/i), "135");
    await user.type(screen.getByLabelText(/^contraseña$/i), "worker-password-1");
    await user.click(screen.getByRole("button", { name: /cerrar caja/i }));

    const stub = await screen.findByRole("region", { name: /cierre de caja/i });
    expect(stub).toHaveTextContent(/yape\/plin.*s\/ 90\.00/i);
  });
});
