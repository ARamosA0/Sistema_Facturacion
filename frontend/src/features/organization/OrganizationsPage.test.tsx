import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi } from "../../test/api";
import { adminPrincipal, organization, organization2 } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";

useTestCleanup();

const created = {
  organization: { id: "01a20917-aefb-76f1-8c37-152c6cbe4cc9", legal_name: "Nuevo SAC", tax_id: "20999999999" },
  owner: {
    id: "01a20917-b000-7000-8000-0000000000bb",
    organization_id: "01a20917-aefb-76f1-8c37-152c6cbe4cc9",
    email: "owner@nuevo.test",
    role: "owner",
    point_of_sale_id: null,
  },
};

describe("OrganizationsPage (admin)", () => {
  it("shows every organization and only admin navigation", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: adminPrincipal },
      "GET /v1/organizations": { status: 200, body: [organization, organization2] },
    });
    renderApp("/organizations");

    expect(await screen.findByText("Transportes Demo SAC")).toBeVisible();
    expect(screen.getByText("Expreso Sur EIRL")).toBeVisible();
    expect(screen.getByRole("link", { name: /^organizaciones$/i })).toBeVisible();
    expect(screen.queryByRole("link", { name: /^trabajadores$/i })).toBeNull();
  });

  it("creates an organization together with its owner", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: adminPrincipal },
      "GET /v1/organizations": (_b, n) => ({ status: 200, body: n === 0 ? [organization] : [organization, created.organization] }),
      "POST /v1/organizations": { status: 201, body: created },
    });
    const { user } = renderApp("/organizations");

    await user.click(await screen.findByRole("button", { name: /nueva organización/i }));
    await user.type(await screen.findByLabelText(/razón social/i), "Nuevo SAC");
    await user.type(screen.getByLabelText(/ruc/i), "20999999999");
    await user.type(screen.getByLabelText(/correo del propietario/i), "owner@nuevo.test");
    await user.type(screen.getByLabelText(/contraseña del propietario/i), "owner-password-1");
    await user.click(screen.getByRole("button", { name: /crear organización/i }));

    expect(await screen.findByText("Nuevo SAC")).toBeVisible();
    expect(calls.find((c) => c.method === "POST")?.body).toEqual({
      legal_name: "Nuevo SAC",
      tax_id: "20999999999",
      owner: { email: "owner@nuevo.test", password: "owner-password-1" },
    });
  });

  it("sends a null RUC when it is left empty and rejects malformed ones", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: adminPrincipal },
      "GET /v1/organizations": { status: 200, body: [] },
      "POST /v1/organizations": { status: 201, body: created },
    });
    const { user } = renderApp("/organizations");

    await user.click(await screen.findByRole("button", { name: /nueva organización/i }));
    await user.type(await screen.findByLabelText(/razón social/i), "Nuevo SAC");
    await user.type(screen.getByLabelText(/ruc/i), "123");
    await user.type(screen.getByLabelText(/correo del propietario/i), "owner@nuevo.test");
    await user.type(screen.getByLabelText(/contraseña del propietario/i), "owner-password-1");
    await user.click(screen.getByRole("button", { name: /crear organización/i }));
    expect(await screen.findByText(/el ruc debe tener 11 dígitos/i)).toBeVisible();
    expect(calls.some((c) => c.method === "POST")).toBe(false);

    await user.clear(screen.getByLabelText(/ruc/i));
    await user.click(screen.getByRole("button", { name: /crear organización/i }));
    expect(await screen.findByRole("status")).toBeVisible();
    expect((calls.find((c) => c.method === "POST")?.body as { tax_id: unknown }).tax_id).toBeNull();
  });
});
