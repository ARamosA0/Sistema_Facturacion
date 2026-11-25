import { fireEvent, screen, waitFor } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi } from "../../test/api";
import { ORG_ID, ownerPrincipal } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";
import { juan } from "./fixtures";

useTestCleanup();

const base = `/v1/organizations/${ORG_ID}`;

describe("DriversPage", () => {
  it("registers a driver and rejects an unknown license category", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET ${base}/drivers`]: (_b, n) => ({ status: 200, body: n === 0 ? [] : [juan] }),
      [`POST ${base}/drivers`]: { status: 201, body: juan },
    });
    const { user } = renderApp("/drivers");

    expect(await screen.findByText(/aún no hay conductores/i)).toBeVisible();
    await user.click(screen.getByRole("button", { name: /nuevo conductor/i }));
    await user.type(screen.getByLabelText(/^nombres$/i), "Juan");
    await user.type(screen.getByLabelText(/^apellidos$/i), "Pérez");
    await user.type(screen.getByLabelText(/^dni$/i), "11111111");
    await user.type(screen.getByLabelText(/^teléfono$/i), "987654321");
    await user.type(screen.getByLabelText(/número de licencia/i), "Q12345678");
    // date inputs are set directly: user-event does not type into them
    fireEvent.change(screen.getByLabelText(/vencimiento de la licencia/i), { target: { value: "2030-12-31" } });
    await user.click(screen.getByRole("button", { name: /registrar conductor/i }));
    expect(await screen.findByText(/elige la categoría/i)).toBeVisible();
    expect(calls.some((c) => c.method === "POST")).toBe(false);

    await user.selectOptions(screen.getByLabelText(/categoría de licencia/i), "A-IIIb");
    await user.click(screen.getByRole("button", { name: /registrar conductor/i }));

    expect(await screen.findByRole("cell", { name: "Juan Pérez" })).toBeVisible();
    expect(calls.find((c) => c.method === "POST")?.body).toEqual({
      first_name: "Juan",
      last_name: "Pérez",
      dni: "11111111",
      phone: "987654321",
      license_number: "Q12345678",
      license_category: "A-IIIb",
      license_expires_on: "2030-12-31",
    });
  });

  it("deactivates a driver", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET ${base}/drivers`]: (_b, n) => ({ status: 200, body: [n === 0 ? juan : { ...juan, active: false }] }),
      [`PATCH ${base}/drivers/${juan.id}`]: { status: 200, body: { ...juan, active: false } },
    });
    const { user } = renderApp("/drivers");

    await user.click(await screen.findByRole("button", { name: /desactivar/i }));
    expect(await screen.findByRole("button", { name: /^activar/i })).toBeVisible();
    const { id: _id, organization_id: _org, ...fields } = juan;
    expect(calls.find((c) => c.method === "PATCH")?.body).toEqual({ ...fields, active: false });
  });

  it("keeps a driver deactivated while its edit form is open", async () => {
    let active = true;
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET ${base}/drivers`]: () => ({ status: 200, body: [{ ...juan, active }] }),
      [`PATCH ${base}/drivers/${juan.id}`]: (body) => {
        active = (body as { active: boolean }).active;
        return { status: 200, body: { ...juan, active } };
      },
    });
    const { user } = renderApp("/drivers");

    await user.click(await screen.findByRole("button", { name: /editar/i }));
    await user.click(screen.getByRole("button", { name: /desactivar/i }));
    expect(await screen.findByRole("button", { name: /^activar/i })).toBeVisible();
    await user.click(screen.getByRole("button", { name: /guardar cambios/i }));

    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(calls.filter((c) => c.method === "PATCH").map((c) => (c.body as { active: boolean }).active)).toEqual([false, false]);
  });
});
