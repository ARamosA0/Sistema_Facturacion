import { fireEvent, screen, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { mockApi } from "../../test/api";
import { ORG_ID, POS_A, ownerPrincipal, posA, posB } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";

useTestCleanup();

const base = `/v1/organizations/${ORG_ID}`;
const ids = ["11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222", "33333333-3333-4333-8333-333333333333"];
const doc = (over: Record<string, unknown>) => ({
  id: ids[0],
  sale_id: ids[1],
  point_of_sale_id: POS_A,
  kind: "boleta",
  series: "B001",
  number: 1,
  customer_document: "12345678",
  customer_name: null,
  total_amount: 4500,
  currency: "PEN",
  issued_at: "2026-11-25T15:00:00Z",
  status: "accepted",
  rejection_reason: null,
  ...over,
});
const order = (over: Record<string, unknown>) => ({
  id: ids[0],
  sale_id: ids[1],
  point_of_sale_id: POS_A,
  provider: "fakepay",
  provider_reference: "op-1",
  amount: 4500,
  currency: "PEN",
  status: "paid",
  created_at: "2026-11-25T15:00:00Z",
  expires_at: "2026-11-25T15:10:00Z",
  paid_at: "2026-11-25T15:02:00Z",
  ...over,
});
const reads = (documents: unknown[], orders: unknown[]) => ({
  "GET /v1/me": { status: 200, body: ownerPrincipal },
  [`GET ${base}/points-of-sale`]: { status: 200, body: [posA, posB] },
  [`GET ${base}/fiscal-documents`]: { status: 200, body: documents },
  [`GET ${base}/passenger-payment-orders`]: { status: 200, body: orders },
});
const asked = (path: string) => vi.mocked(fetch).mock.calls.map(([url]) => String(url)).filter((u) => u.includes(path));

describe("HistoryPage", () => {
  it("lists the day's documents and charges and points at what needs the owner", async () => {
    mockApi(
      reads(
        [
          doc({}),
          doc({ id: ids[2], kind: "factura", series: "F001", customer_document: "20123456789", customer_name: "Transportes SAC", status: "rejected", rejection_reason: "RUC no habido" }),
        ],
        [order({}), order({ id: ids[2], provider_reference: "op-2", status: "paid_after_expiry" }), order({ id: ids[1], provider_reference: "op-3", status: "pending", paid_at: null })],
      ),
    );
    renderApp("/history");

    const boleta = await screen.findByRole("row", { name: /B001-00000001/ });
    expect(within(boleta).getByText("Aceptado")).toBeVisible();
    expect(boleta).toHaveTextContent("12345678");
    expect(boleta).toHaveTextContent("S/ 45.00");
    expect(boleta).toHaveTextContent("Agencia Lima");
    const factura = screen.getByRole("row", { name: /F001-00000001/ });
    expect(factura).toHaveTextContent("Transportes SAC");
    expect(factura).toHaveTextContent(/rechazado.*RUC no habido/i);

    expect(screen.getByRole("row", { name: /op-1/ })).toHaveTextContent("Pagado");
    expect(screen.getByRole("row", { name: /op-2/ })).toHaveTextContent(/pagado fuera de plazo.*devolver/i);
    expect(screen.getByRole("row", { name: /op-3/ })).toHaveTextContent(/venció sin pago/i);
  });

  it("asks for today in Peru and then for the day the owner picks", async () => {
    mockApi(reads([], []));
    renderApp("/history");

    expect(await screen.findByText(/no hay comprobantes este día/i)).toBeVisible();
    expect(screen.getByText(/no hay cobros yape\/plin este día/i)).toBeVisible();
    const today = new Date().toLocaleDateString("en-CA", { timeZone: "America/Lima" });
    expect(asked(`/fiscal-documents?date=${today}`)).toHaveLength(1);

    fireEvent.change(screen.getByLabelText(/^día$/i), { target: { value: "2026-11-20" } });
    await vi.waitFor(() => expect(asked("/passenger-payment-orders?date=2026-11-20")).toHaveLength(1));
    expect(asked("/fiscal-documents?date=2026-11-20")).toHaveLength(1);
  });
});
