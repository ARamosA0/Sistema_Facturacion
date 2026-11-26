import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi, type ApiCall } from "../../test/api";
import { ORG_ID, ownerPrincipal } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";

useTestCleanup();

const base = `/v1/organizations/${ORG_ID}`;
const plan = (id: string, name: string, price: number, max: number | null) => ({
  id,
  name,
  price_amount: price,
  currency: "PEN",
  max_points_of_sale: max,
  active: true,
  created_at: "2026-11-20T15:00:00Z",
});
const basic = plan("11111111-1111-4111-8111-111111111111", "Básico", 9900, 2);
const pro = plan("22222222-2222-4222-8222-222222222222", "Pro", 19900, null);
const subscription = (over: Record<string, unknown> = {}) => ({
  status: "trial",
  paid_through: "2026-12-10T15:00:00Z",
  grace_ends_at: "2026-12-17T15:00:00Z",
  plan: null,
  has_payment_method: false,
  next_charge_at: null,
  plans: [basic, pro],
  invoices: [],
  ...over,
});
const sent = (calls: ApiCall[], method: string) => calls.filter((c) => c.method === method);

describe("SubscriptionPage", () => {
  it("shows the trial, chooses a plan and leads to the gateway to store the payment method", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET ${base}/subscription`]: { status: 200, body: subscription() },
      [`PUT ${base}/subscription/plan`]: { status: 200, body: subscription({ plan: basic }) },
      [`POST ${base}/subscription/checkout`]: { status: 201, body: { checkout_url: "https://pagos.example/checkout/1" } },
    });
    const { user } = renderApp("/subscription");

    expect(await screen.findByText(/prueba gratis hasta/i)).toBeVisible();
    expect(screen.getByRole("radio", { name: /pro.*S\/ 199\.00.*sin límite/i })).toBeVisible();
    await user.click(screen.getByRole("radio", { name: /básico.*S\/ 99\.00.*hasta 2 puntos/i }));
    await user.click(screen.getByRole("button", { name: /elegir plan/i }));
    expect(sent(calls, "PUT")[0].body).toEqual({ plan_id: basic.id });
    expect(await screen.findByText(/tu plan: básico/i)).toBeVisible();

    await user.click(screen.getByRole("button", { name: /registrar medio de pago/i }));
    expect(await screen.findByRole("link", { name: /continuar en la página de pago/i })).toHaveAttribute(
      "href",
      "https://pagos.example/checkout/1",
    );
  });

  it("explains a plan below the organization's points of sale", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET ${base}/subscription`]: { status: 200, body: subscription() },
      [`PUT ${base}/subscription/plan`]: { status: 409, body: { error: "plan_limit" } },
    });
    const { user } = renderApp("/subscription");

    await user.click(await screen.findByRole("radio", { name: /básico/i }));
    await user.click(screen.getByRole("button", { name: /elegir plan/i }));
    expect(await screen.findByText(/más puntos de venta de los que permite ese plan/i)).toBeVisible();
  });

  it("warns on every page while the renewal is in grace and lists the invoices", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET ${base}/subscription`]: {
        status: 200,
        body: subscription({
          status: "grace",
          plan: basic,
          has_payment_method: true,
          next_charge_at: "2026-12-11T15:00:00Z",
          invoices: [
            {
              id: "33333333-3333-4333-8333-333333333333",
              plan_name: "Básico",
              amount: 9900,
              currency: "PEN",
              status: "open",
              attempts: 1,
              period_start: null,
              period_end: null,
              paid_at: null,
              created_at: "2026-12-10T15:00:00Z",
            },
          ],
        }),
      },
    });
    renderApp("/subscription");

    const notice = await screen.findByRole("alert");
    expect(notice).toHaveTextContent(/no pudimos cobrar la renovación/i);
    expect(within(notice).getByRole("link", { name: /ver suscripción/i })).toHaveAttribute("href", "/subscription");
    expect(screen.getByRole("row", { name: /básico/i })).toHaveTextContent(/en cobro.*1 rechazo/i);
  });

  it("says a suspended organization may only read and pay", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET ${base}/subscription`]: { status: 200, body: subscription({ status: "suspended" }) },
    });
    renderApp("/subscription");

    expect(await screen.findByRole("alert")).toHaveTextContent(/suscripción está suspendida.*solo puedes consultar/i);
  });
});
