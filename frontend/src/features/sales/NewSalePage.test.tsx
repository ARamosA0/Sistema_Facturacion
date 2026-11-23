import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi, type ApiCall } from "../../test/api";
import { ORG_ID, POS_A, workerPrincipal } from "../../test/fixtures";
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
  const option = await screen.findByRole("option", { name: /Lima → Huancayo/ });
  await user.selectOptions(screen.getByLabelText(/^salida$/i), option);
  await user.clear(screen.getByLabelText(/pasajeros/i));
  await user.type(screen.getByLabelText(/pasajeros/i), passengers);
}

describe("NewSalePage", () => {
  it("disables sale confirmation when there is no open session", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET ${base}/cash-sessions/current`]: { status: 404, body: { error: "not_found" } },
      [`GET ${base}/departures/sellable`]: { status: 200, body: [departure] },
    });
    renderApp("/sales/new");

    expect(await screen.findByText(/abre tu caja para vender/i)).toBeVisible();
    expect(screen.getByRole("button", { name: /confirmar venta/i })).toBeDisabled();
  });

  it("sells with a fresh idempotency key and shows the server's capacity conflict", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET ${base}/cash-sessions/current`]: { status: 200, body: session },
      [`GET ${base}/departures/sellable`]: { status: 200, body: [departure] },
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
      [`GET ${base}/cash-sessions/current`]: { status: 200, body: session },
      [`GET ${base}/departures/sellable`]: { status: 200, body: [departure] },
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
