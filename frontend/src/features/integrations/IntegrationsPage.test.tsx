import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi, type ApiCall } from "../../test/api";
import { ORG_ID, POS_A, ownerPrincipal, posA, posB } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";

useTestCleanup();

const base = `/v1/organizations/${ORG_ID}`;
const at = "2026-11-25T15:00:00Z";
const reads = (over: Record<string, unknown> = {}) => ({
  "GET /v1/me": { status: 200, body: ownerPrincipal },
  [`GET ${base}/points-of-sale`]: { status: 200, body: [posA, posB] },
  [`GET ${base}/fiscal-settings`]: { status: 200, body: [] },
  [`GET ${base}/fiscal-issuers`]: { status: 200, body: { available: ["fakesunat"], configured: [] } },
  [`GET ${base}/passenger-payment-providers`]: { status: 200, body: { available: ["fakepay"], configured: [] } },
  ...over,
});
const puts = (calls: ApiCall[]) => calls.filter((c) => c.method === "PUT");

describe("IntegrationsPage", () => {
  it("turns on issuance for the organization", async () => {
    const calls = mockApi(reads({ [`PUT ${base}/fiscal-settings`]: { status: 200, body: { point_of_sale_id: null, issue_enabled: true, updated_at: at } } }));
    const { user } = renderApp("/integrations");

    const toggle = await screen.findByRole("checkbox", { name: /emitir comprobantes en las ventas/i });
    expect(toggle).not.toBeChecked();
    await user.click(toggle);
    expect(puts(calls)[0].body).toEqual({ point_of_sale_id: null, issue_enabled: true });
  });

  it("adds a CPE issuer with its credentials and never shows them back", async () => {
    const calls = mockApi(
      reads({
        [`GET ${base}/fiscal-issuers`]: (_b: unknown, n: number) => ({
          status: 200,
          body: { available: ["fakesunat"], configured: n === 0 ? [] : [{ provider: "fakesunat", enabled: true, priority: 1, updated_at: at }] },
        }),
        [`PUT ${base}/fiscal-issuers/fakesunat`]: { status: 200, body: { provider: "fakesunat", enabled: true, priority: 1, updated_at: at } },
      }),
    );
    const { user } = renderApp("/integrations");

    await user.click(await screen.findByRole("button", { name: /agregar emisor/i }));
    const panel = screen.getByRole("dialog", { name: /agregar emisor/i });
    await user.selectOptions(within(panel).getByLabelText(/^proveedor$/i), "fakesunat");
    await user.clear(within(panel).getByLabelText(/^prioridad$/i));
    await user.type(within(panel).getByLabelText(/^prioridad$/i), "1");
    await user.click(within(panel).getByLabelText(/credenciales/i));
    await user.paste('{"api_key":"sk_secret"}');
    await user.click(within(panel).getByRole("button", { name: /guardar emisor/i }));

    expect(await screen.findByRole("row", { name: /fakesunat/i })).toBeVisible();
    expect(puts(calls)[0].body).toEqual({ enabled: true, priority: 1, credentials: { api_key: "sk_secret" } });
    expect(document.body).not.toHaveTextContent("sk_secret");
  });

  it("rejects credentials that are not a JSON object before calling the API", async () => {
    const calls = mockApi(reads());
    const { user } = renderApp("/integrations");

    await user.click(await screen.findByRole("button", { name: /configurar cuenta/i }));
    const panel = screen.getByRole("dialog", { name: /configurar cuenta/i });
    await user.selectOptions(within(panel).getByLabelText(/^cobra$/i), POS_A);
    await user.click(within(panel).getByLabelText(/credenciales/i));
    await user.paste("signing_key");
    await user.click(within(panel).getByRole("button", { name: /guardar cuenta/i }));

    expect(await within(panel).findByText(/escribe las credenciales como un objeto json/i)).toBeVisible();
    expect(puts(calls)).toHaveLength(0);
  });
});
