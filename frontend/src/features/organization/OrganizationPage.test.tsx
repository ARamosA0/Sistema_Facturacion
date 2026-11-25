import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi } from "../../test/api";
import { ORG_ID, organization, ownerPrincipal } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";

useTestCleanup();

const profile = {
  trade_name: null,
  fiscal_address: null,
  department: null,
  province: null,
  district: null,
  ubigeo: null,
  phone: null,
  contact_email: null,
};

describe("OrganizationPage", () => {
  it("edits the organization profile without its legal name or RUC", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET /v1/organizations/${ORG_ID}`]: { status: 200, body: { ...organization, ...profile } },
      [`PATCH /v1/organizations/${ORG_ID}`]: (body) => ({ status: 200, body: { ...organization, ...profile, ...(body as object) } }),
    });
    const { user } = renderApp("/organization");

    expect(await within(await screen.findByRole("main")).findByText("Transportes Demo SAC")).toBeVisible();
    expect(screen.getByText("20123456789")).toBeVisible();
    expect(screen.queryByLabelText(/razón social/i)).toBeNull();
    expect(screen.queryByLabelText(/^ruc$/i)).toBeNull();

    await user.type(screen.getByLabelText(/domicilio fiscal/i), "Av. Grau 123");
    await user.type(screen.getByLabelText(/^ubigeo$/i), "15010");
    await user.click(screen.getByRole("button", { name: /guardar cambios/i }));
    expect(await screen.findByText(/el ubigeo tiene 6 dígitos/i)).toBeVisible();

    await user.type(screen.getByLabelText(/^ubigeo$/i), "1");
    await user.type(screen.getByLabelText(/correo de contacto/i), "contacto@demo.pe");
    await user.click(screen.getByRole("button", { name: /guardar cambios/i }));

    expect(await screen.findByRole("status")).toHaveTextContent(/cambios guardados/i);
    expect(calls.find((c) => c.method === "PATCH")?.body).toEqual({
      ...profile,
      fiscal_address: "Av. Grau 123",
      ubigeo: "150101",
      contact_email: "contacto@demo.pe",
    });
  });
});
