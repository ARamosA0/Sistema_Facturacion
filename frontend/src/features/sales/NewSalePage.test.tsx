import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi, type ApiCall } from "../../test/api";
import { ORG_ID, POS_A, posA, workerPrincipal } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";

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
const departure = {
  id: "01a209f1-1a39-7c2f-92fd-0262b1271802",
  organization_id: ORG_ID,
  route_id: "01a209f1-1a29-72d5-adb3-e60b01c19754",
  departure_at: "2030-01-15T13:30:00Z",
  fare_amount: 4500,
  currency: "PEN",
  capacity: 3,
  sold_count: 1,
  status: "scheduled",
  origin: "Lima",
  destination: "Huancayo",
};
const sale = {
  id: "01a20a08-55b5-7d62-ba21-f8d235028f7a",
  organization_id: ORG_ID,
  cash_session_id: session.id,
  point_of_sale_id: POS_A,
  seller_id: workerPrincipal.user_id,
  departure_id: departure.id,
  passenger_count: 2,
  unit_fare_amount: 4500,
  total_amount: 9000,
  currency: "PEN",
  payment_method: "cash",
  status: "confirmed",
  created_at: "2026-11-23T14:00:00Z",
};

const keyOf = (c: ApiCall) => (c.init?.headers as Record<string, string>)["Idempotency-Key"];
const posts = (calls: ApiCall[]) => calls.filter((c) => c.method === "POST");

async function chooseDeparture(user: ReturnType<typeof renderApp>["user"], passengers: string) {
  await user.click(await screen.findByRole("radio", { name: /Lima → Huancayo/ }));
  await user.clear(screen.getByLabelText(/pasajeros/i));
  await user.type(screen.getByLabelText(/pasajeros/i), passengers);
}

describe("NewSalePage", () => {
  it("offers to open the register instead of a sale when there is no open session", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET ${base}/points-of-sale/${POS_A}`]: { status: 200, body: posA },
      [`GET ${base}/cash-sessions/current`]: { status: 404, body: { error: "not_found" } },
      [`GET ${base}/business-days/current`]: { status: 200, body: day },
      [`GET ${base}/departures/sellable`]: { status: 200, body: [departure] },
    });
    renderApp("/sales/new");

    expect(await screen.findByRole("button", { name: /abrir caja/i })).toBeVisible();
    expect(screen.queryByRole("button", { name: /confirmar venta/i })).toBeNull();
  });

  it("sells with a fresh idempotency key and shows the server's capacity conflict", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET ${base}/points-of-sale/${POS_A}`]: { status: 200, body: posA },
      [`GET ${base}/cash-sessions/current`]: { status: 200, body: session },
      [`GET ${base}/departures/sellable`]: { status: 200, body: [departure] },
      [`GET ${base}/reports/my-cash-session`]: { status: 200, body: report(0, 0) },
      [`POST ${base}/sales`]: (_body, n) =>
        n === 0 ? { status: 201, body: sale } : { status: 409, body: { error: "insufficient_capacity" } },
    });
    const { user } = renderApp("/sales/new");

    await chooseDeparture(user, "2");
    expect(screen.getByText("S/ 90.00")).toBeVisible(); // total preview: fare × passengers
    await user.click(screen.getByRole("button", { name: /confirmar venta/i }));
    expect(await screen.findByRole("status")).toHaveTextContent(/venta registrada.*S\/ 90\.00/i);
    expect(posts(calls)[0].body).toEqual({ cash_session_id: session.id, departure_id: departure.id, passenger_count: 2 });

    await chooseDeparture(user, "2");
    await user.click(screen.getByRole("button", { name: /confirmar venta/i }));
    expect(await screen.findByText(/no hay cupos suficientes/i)).toBeVisible();
    const [first, second] = posts(calls).map(keyOf);
    expect(first).toMatch(/^[0-9a-f-]{36}$/);
    expect(second).not.toBe(first); // each sale has its own key
  });

  it("retries a sale lost to a network failure with the same idempotency key", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET ${base}/points-of-sale/${POS_A}`]: { status: 200, body: posA },
      [`GET ${base}/cash-sessions/current`]: { status: 200, body: session },
      [`GET ${base}/departures/sellable`]: { status: 200, body: [departure] },
      [`GET ${base}/reports/my-cash-session`]: { status: 200, body: report(0, 0) },
      [`POST ${base}/sales`]: (_body, n) => {
        if (n === 0) throw new TypeError("network down");
        return { status: 201, body: sale };
      },
    });
    const { user } = renderApp("/sales/new");

    await chooseDeparture(user, "2");
    await user.click(screen.getByRole("button", { name: /confirmar venta/i }));
    expect(await screen.findByText(/no se pudo conectar/i)).toBeVisible();
    await user.click(screen.getByRole("button", { name: /confirmar venta/i }));
    expect(await screen.findByRole("status")).toHaveTextContent(/venta registrada/i);

    const [first, retry] = posts(calls).map(keyOf);
    expect(retry).toBe(first);
  });
});

// Phase 1 of wave 1.7: the sale screen is the worker's landing and opens what it needs in place.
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
const report = (sales: number, total: number) => ({
  cash_session: {
    id: session.id,
    point_of_sale_id: POS_A,
    business_day_id: day.id,
    opened_by: workerPrincipal.user_id,
    opened_at: session.opened_at,
    opening_amount: 5000,
    status: "open",
    closed_by: null,
    closed_at: null,
    cash_sales_amount: null,
    expected_amount: null,
    declared_amount: null,
    difference_amount: null,
    sales_count: sales,
    passenger_count: sales * 2,
    total_amount: total,
    document_id: null,
  },
  rows: [],
  totals: { sales_count: sales, passenger_count: sales * 2, total_amount: total },
});

describe("Sale counter", () => {
  it("opens the day and the register without leaving the sale screen", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET ${base}/points-of-sale/${POS_A}`]: { status: 200, body: posA },
      [`GET ${base}/cash-sessions/current`]: { status: 404, body: { error: "not_found" } },
      [`GET ${base}/business-days/current`]: { status: 404, body: { error: "not_found" } },
      [`POST ${base}/business-days`]: { status: 201, body: day },
      [`POST ${base}/cash-sessions`]: { status: 201, body: session },
      [`GET ${base}/departures/sellable`]: { status: 200, body: [departure] },
      [`GET ${base}/reports/my-cash-session`]: { status: 200, body: report(0, 0) },
    });
    const { user } = renderApp("/sales");

    await user.click(await screen.findByRole("button", { name: /abrir día/i }));
    expect(screen.queryByRole("button", { name: /confirmar venta/i })).toBeNull(); // nothing the server would reject
    await user.type(await screen.findByLabelText(/monto inicial/i), "50");
    await user.click(screen.getByRole("button", { name: /abrir caja/i }));

    expect(await screen.findByRole("radio", { name: /Lima → Huancayo/ })).toBeEnabled();
    expect(screen.getByRole("button", { name: /confirmar venta/i })).toBeEnabled();
  });

  it("sells with the passenger stepper and shows the ticket next to the register's figures", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET ${base}/points-of-sale/${POS_A}`]: { status: 200, body: posA },
      [`GET ${base}/cash-sessions/current`]: { status: 200, body: session },
      [`GET ${base}/departures/sellable`]: { status: 200, body: [departure] },
      [`GET ${base}/reports/my-cash-session`]: (_body, n) => ({ status: 200, body: n === 0 ? report(0, 0) : report(1, 9000) }),
      [`POST ${base}/sales`]: { status: 201, body: sale },
    });
    const { user } = renderApp("/sales");

    expect(await screen.findByText("Agencia Lima")).toBeVisible();
    const register = screen.getByRole("complementary", { name: /mi caja/i });
    expect(register).toHaveTextContent("S/ 50.00"); // opening amount
    await user.click(await screen.findByRole("radio", { name: /Lima → Huancayo.*2 disponibles/ }));
    await user.click(screen.getByRole("button", { name: /agregar un pasajero/i }));
    expect(screen.getByLabelText(/pasajeros/i)).toHaveValue("2");
    expect(screen.getByText("S/ 90.00")).toBeVisible();
    await user.click(screen.getByRole("button", { name: /confirmar venta/i }));

    const ticket = await screen.findByRole("status");
    expect(ticket).toHaveTextContent(/venta registrada/i);
    expect(ticket).toHaveTextContent("Lima → Huancayo");
    expect(ticket).toHaveTextContent("2 pasajeros");
    expect(ticket).toHaveTextContent("S/ 90.00");
    expect(await within(register).findByText(/1 venta/)).toBeVisible(); // the projection catches up
    expect(screen.getByRole("radio", { name: /Lima → Huancayo/ })).not.toBeChecked(); // ready for the next passenger
  });
});

describe("Sale counter with fiscal documents", () => {
  const issuing = (enabled: boolean) => ({ [`GET ${base}/fiscal-settings/effective`]: { status: 200, body: { issue_enabled: enabled } } });
  const counter = {
    "GET /v1/me": { status: 200, body: workerPrincipal },
    [`GET ${base}/points-of-sale/${POS_A}`]: { status: 200, body: posA },
    [`GET ${base}/cash-sessions/current`]: { status: 200, body: session },
    [`GET ${base}/departures/sellable`]: { status: 200, body: [departure] },
    [`GET ${base}/reports/my-cash-session`]: { status: 200, body: report(0, 0) },
  };

  it("asks for the passenger's DNI on a boleta and sends the choice with the sale", async () => {
    const calls = mockApi({ ...counter, ...issuing(true), [`POST ${base}/sales`]: { status: 201, body: sale } });
    const { user } = renderApp("/sales");

    await user.click(await screen.findByRole("radio", { name: /Lima → Huancayo/ }));
    expect(screen.getByRole("radio", { name: /^boleta$/i })).toBeChecked();
    await user.click(screen.getByRole("button", { name: /confirmar venta/i }));
    expect(await screen.findByText(/ingresa el dni del pasajero/i)).toBeVisible();
    expect(posts(calls)).toHaveLength(0);

    await user.type(screen.getByLabelText(/^dni del pasajero$/i), "12345678");
    await user.click(screen.getByRole("button", { name: /confirmar venta/i }));
    await screen.findByRole("status");
    expect(posts(calls)[0].body).toMatchObject({ fiscal_issue_choice: { kind: "boleta", customer_document: "12345678" } });
  });

  it("asks for the RUC and the legal name on a factura", async () => {
    const calls = mockApi({ ...counter, ...issuing(true), [`POST ${base}/sales`]: { status: 201, body: sale } });
    const { user } = renderApp("/sales");

    await user.click(await screen.findByRole("radio", { name: /Lima → Huancayo/ }));
    await user.click(screen.getByRole("radio", { name: /^factura$/i }));
    expect(screen.queryByLabelText(/^dni del pasajero$/i)).toBeNull();
    await user.type(screen.getByLabelText(/^ruc$/i), "20123456789");
    await user.click(screen.getByRole("button", { name: /confirmar venta/i }));
    expect(await screen.findByText(/ingresa la razón social/i)).toBeVisible();

    await user.type(screen.getByLabelText(/^razón social$/i), "Expreso Sur SAC");
    await user.click(screen.getByRole("button", { name: /confirmar venta/i }));
    await screen.findByRole("status");
    expect(posts(calls)[0].body).toMatchObject({
      fiscal_issue_choice: { kind: "factura", customer_document: "20123456789", customer_name: "Expreso Sur SAC" },
    });
  });

  it("asks nothing fiscal when the point does not issue documents", async () => {
    const calls = mockApi({ ...counter, ...issuing(false), [`POST ${base}/sales`]: { status: 201, body: sale } });
    const { user } = renderApp("/sales");

    await user.click(await screen.findByRole("radio", { name: /Lima → Huancayo/ }));
    expect(screen.queryByRole("radio", { name: /^boleta$/i })).toBeNull();
    await user.click(screen.getByRole("button", { name: /confirmar venta/i }));
    await screen.findByRole("status");
    expect(posts(calls)[0].body).not.toHaveProperty("fiscal_issue_choice");
  });
});

describe("Sale counter with Yape/Plin and documents", () => {
  const counter = {
    "GET /v1/me": { status: 200, body: workerPrincipal },
    [`GET ${base}/points-of-sale/${POS_A}`]: { status: 200, body: posA },
    [`GET ${base}/cash-sessions/current`]: { status: 200, body: session },
    [`GET ${base}/departures/sellable`]: { status: 200, body: [departure] },
    [`GET ${base}/reports/my-cash-session`]: { status: 200, body: report(0, 0) },
  };
  const pendingSale = { ...sale, payment_method: "yape_plin", status: "pending_payment", payment_expires_at: "2030-01-01T00:00:00Z" };
  const order = (status: string) => ({
    id: "01a20a08-55b5-7d62-ba21-f8d235028f7b", sale_id: sale.id, provider: "fakepay", provider_reference: "fake-1",
    amount: 9000, currency: "PEN", status, expires_at: "2030-01-01T00:00:00Z",
    payment_url: "/v1/webhooks/dev/fakepay/pay?order=1", qr_data: "/v1/webhooks/dev/fakepay/pay?order=1",
  });

  it("charges a Yape/Plin sale through its payment link and shows the ticket once paid", async () => {
    const calls = mockApi({
      ...counter,
      [`GET ${base}/passenger-payment-providers/effective`]: { status: 200, body: { available: true } },
      [`POST ${base}/sales`]: { status: 201, body: pendingSale },
      [`POST ${base}/sales/${sale.id}/payment-order`]: { status: 201, body: order("pending") },
      [`GET ${base}/sales/${sale.id}/payment-order`]: (_b, n) => ({ status: 200, body: order(n === 0 ? "pending" : "paid") }),
    });
    const { user } = renderApp("/sales");

    await user.click(await screen.findByRole("radio", { name: /Lima → Huancayo/ }));
    await user.click(screen.getByRole("radio", { name: /^yape\/plin$/i }));
    await user.click(screen.getByRole("button", { name: /confirmar venta/i }));

    const charge = await screen.findByRole("region", { name: /cobro yape\/plin/i });
    expect(within(charge).getByRole("link", { name: /abrir enlace de pago/i })).toHaveAttribute("href", order("pending").payment_url);
    expect(posts(calls)[0].body).toMatchObject({ payment_method: "yape_plin" });
    expect(await screen.findByRole("status", {}, { timeout: 5000 })).toHaveTextContent(/venta registrada/i);
    expect(screen.queryByRole("region", { name: /cobro yape\/plin/i })).toBeNull();
  });

  it("follows the sale's document on the ticket until it is issued", async () => {
    mockApi({
      ...counter,
      [`GET ${base}/fiscal-settings/effective`]: { status: 200, body: { issue_enabled: true } },
      [`POST ${base}/sales`]: { status: 201, body: { ...sale, fiscal_kind: "boleta", customer_document: "12345678" } },
      [`GET ${base}/sales/${sale.id}/fiscal-document`]: (_b, n) =>
        n === 0
          ? { status: 404, body: { error: "not_found" } }
          : { status: 200, body: { kind: "boleta", series: "B001", number: 1, status: n === 1 ? "pending_issue" : "accepted" } },
    });
    const { user } = renderApp("/sales");

    await user.click(await screen.findByRole("radio", { name: /Lima → Huancayo/ }));
    await user.type(screen.getByLabelText(/^dni del pasajero$/i), "12345678");
    await user.click(screen.getByRole("button", { name: /confirmar venta/i }));

    const ticket = await screen.findByRole("status");
    await within(ticket).findByText(/B001-00000001/, {}, { timeout: 8000 });
    await within(ticket).findByText(/emitido/i, {}, { timeout: 8000 });
  }, 15000);
});
