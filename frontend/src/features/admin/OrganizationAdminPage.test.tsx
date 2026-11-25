import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi } from "../../test/api";
import { ORG_ID, adminPrincipal, organization, posA } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";
import { worker } from "../workers/fixtures";

useTestCleanup();

const base = `/v1/organizations/${ORG_ID}`;
const owner = { ...worker, id: "01a20917-b000-7000-8000-0000000000ac", email: "eva@demo.test", role: "owner", point_of_sale_id: null, first_name: "Eva", last_name: "Paz", dni: "87654321" };

describe("OrganizationAdminPage", () => {
  it("lets the admin correct the legal name and create an owner", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: adminPrincipal },
      [`GET ${base}`]: { status: 200, body: organization },
      [`PATCH ${base}`]: (body) => ({ status: 200, body: { ...organization, ...(body as object) } }),
      [`GET ${base}/points-of-sale`]: { status: 200, body: [posA] },
      [`GET ${base}/users`]: (_b, n) => ({ status: 200, body: n === 0 ? [worker] : [owner, worker] }),
      [`POST ${base}/owners`]: { status: 201, body: owner },
    });
    const { user } = renderApp(`/organizations/${ORG_ID}`);

    const legalName = await screen.findByLabelText(/razón social/i);
    expect(screen.getByRole("cell", { name: "Agencia Lima" })).toBeVisible();
    expect(await screen.findByRole("row", { name: /ana quispe/i })).toHaveTextContent("Trabajador");
    await user.clear(legalName);
    await user.type(legalName, "Transportes Demo S.A.C.");
    await user.click(screen.getByRole("button", { name: /guardar cambios/i }));
    expect(await screen.findByText(/cambios guardados/i)).toBeVisible();
    expect(calls.find((c) => c.method === "PATCH")?.body).toMatchObject({ legal_name: "Transportes Demo S.A.C.", tax_id: "20123456789" });

    await user.click(screen.getByRole("button", { name: /nuevo propietario/i }));
    const form = screen.getByRole("form", { name: /nuevo propietario/i });
    await user.type(within(form).getByLabelText(/^correo$/i), "eva@demo.test");
    await user.type(within(form).getByLabelText(/^contraseña$/i), "owner-password-1");
    await user.type(within(form).getByLabelText(/^nombres$/i), "Eva");
    await user.type(within(form).getByLabelText(/^apellidos$/i), "Paz");
    await user.type(within(form).getByLabelText(/^dni$/i), "87654321");
    await user.type(within(form).getByLabelText(/^teléfono$/i), "987654323");
    await user.click(within(form).getByRole("button", { name: /crear propietario/i }));

    expect(await screen.findByRole("row", { name: /eva paz/i })).toHaveTextContent("Propietario");
    expect(calls.find((c) => c.method === "POST")?.body).toEqual({
      email: "eva@demo.test",
      password: "owner-password-1",
      first_name: "Eva",
      last_name: "Paz",
      dni: "87654321",
      phone: "987654323",
    });
  });
});
