import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi } from "../../test/api";
import { ORG_ID, POS_B, ownerPrincipal, posA, posB } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";
import { worker } from "./fixtures";

useTestCleanup();

const base = `/v1/organizations/${ORG_ID}`;
const points = { [`GET ${base}/points-of-sale`]: { status: 200, body: [posA, posB] } };

describe("WorkerPage", () => {
  it("edits a worker and deactivates it", async () => {
    const inactive = { status: "inactive", deactivated_at: "2026-11-24T15:00:00Z" };
    let deactivated = false;
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      ...points,
      [`GET ${base}/users/${worker.id}`]: () => ({
        status: 200,
        body: { ...worker, has_open_cash_session: false, ...(deactivated && inactive) },
      }),
      [`PATCH ${base}/users/${worker.id}`]: (body) => ({ status: 200, body: { ...worker, ...(body as object) } }),
      [`POST ${base}/users/${worker.id}/deactivate`]: () => {
        deactivated = true;
        return { status: 200, body: { ...worker, ...inactive } };
      },
    });
    const { user } = renderApp(`/workers/${worker.id}`);

    expect(await screen.findByText(/caja abierta: no/i)).toBeVisible();
    const phone = screen.getByLabelText(/^teléfono$/i);
    expect(phone).toHaveValue("987654321");
    await user.clear(phone);
    await user.type(phone, "912345678");
    await user.selectOptions(screen.getByLabelText(/punto de venta/i), "Agencia Norte");
    await user.click(screen.getByRole("button", { name: /guardar cambios/i }));

    expect(await screen.findByRole("status")).toHaveTextContent(/cambios guardados/i);
    expect(calls.find((c) => c.method === "PATCH")?.body).toEqual({
      first_name: "Ana",
      last_name: "Quispe",
      dni: "12345678",
      phone: "912345678",
      point_of_sale_id: POS_B,
    });

    await user.click(screen.getByRole("button", { name: /dar de baja/i }));
    await user.click(screen.getByRole("button", { name: /confirmar baja/i }));
    expect(await screen.findByRole("button", { name: /reactivar/i })).toBeVisible();
    expect(screen.getByText("Inactivo")).toBeVisible();
    expect(calls.some((c) => c.method === "POST" && c.path.endsWith("/deactivate"))).toBe(true);
  });

  it("explains why a worker with an open register keeps its point", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      ...points,
      [`GET ${base}/users/${worker.id}`]: { status: 200, body: { ...worker, has_open_cash_session: true } },
      [`PATCH ${base}/users/${worker.id}`]: { status: 409, body: { error: "cash_session_open" } },
    });
    const { user } = renderApp(`/workers/${worker.id}`);

    expect(await screen.findByText(/caja abierta: sí/i)).toBeVisible();
    await user.selectOptions(screen.getByLabelText(/punto de venta/i), "Agencia Norte");
    await user.click(screen.getByRole("button", { name: /guardar cambios/i }));

    expect(await screen.findByRole("alert")).toHaveTextContent(/tiene una caja abierta/i);
    expect(screen.getByLabelText(/punto de venta/i)).toHaveValue(POS_B); // the form keeps the choice
  });
});

describe("WorkerPage deactivation", () => {
  it("asks before taking a worker's access away, and can step back", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      ...points,
      [`GET ${base}/users/${worker.id}`]: { status: 200, body: { ...worker, has_open_cash_session: false } },
    });
    const { user } = renderApp(`/workers/${worker.id}`);

    await user.click(await screen.findByRole("button", { name: /dar de baja/i }));
    expect(screen.getByText(/¿dar de baja a ana quispe\?/i)).toBeVisible();
    await user.click(screen.getByRole("button", { name: /cancelar/i }));

    expect(screen.getByRole("button", { name: /dar de baja/i })).toBeVisible();
    expect(calls.some((c) => c.method === "POST")).toBe(false);
  });
});
