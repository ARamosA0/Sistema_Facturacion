import { screen, within } from "@testing-library/react";
import type { UserEvent } from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { mockApi } from "../../test/api";
import { ORG_ID, POS_B, adminPrincipal, ownerPrincipal, posA, posB } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";
import { worker } from "./fixtures";

useTestCleanup();

const listPath = `GET /v1/organizations/${ORG_ID}/points-of-sale`;
const createPath = `POST /v1/organizations/${ORG_ID}/workers`;
const usersPath = `GET /v1/organizations/${ORG_ID}/users`;
const profile = { first_name: "Ana María", last_name: "Quispe Rojas", dni: "12345678", phone: "987654321" };

async function fillProfile(user: UserEvent) {
  await user.type(screen.getByLabelText(/^nombres$/i), profile.first_name);
  await user.type(screen.getByLabelText(/^apellidos$/i), profile.last_name);
  await user.type(screen.getByLabelText(/^dni$/i), profile.dni);
  await user.type(screen.getByLabelText(/^teléfono$/i), profile.phone);
}

describe("WorkersPage", () => {
  it("requires one point of sale before submitting a worker", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [listPath]: { status: 200, body: [posA, posB] },
      [usersPath]: { status: 200, body: [] },
    });
    const { user } = renderApp("/workers");

    await user.click(await screen.findByRole("button", { name: /nuevo trabajador/i }));
    await user.type(await screen.findByLabelText(/^correo$/i), "worker@demo.test");
    await user.type(screen.getByLabelText(/^contraseña$/i), "worker-password-1");
    await user.click(screen.getByRole("button", { name: /crear trabajador/i }));

    expect(await screen.findByText(/selecciona un punto de venta/i)).toBeVisible();
    expect(calls.some((c) => c.method === "POST")).toBe(false);
  });

  it("asks to create a point of sale first when there is none", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [listPath]: { status: 200, body: [] },
      [usersPath]: { status: 200, body: [] },
    });
    renderApp("/workers");

    expect(await screen.findByText(/crea primero un punto de venta/i)).toBeVisible();
    expect(screen.getByRole("button", { name: /nuevo trabajador/i })).toBeDisabled();
  });

  it("rejects short passwords before calling the API", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [listPath]: { status: 200, body: [posA] },
      [usersPath]: { status: 200, body: [] },
    });
    const { user } = renderApp("/workers");

    await user.click(await screen.findByRole("button", { name: /nuevo trabajador/i }));
    await user.type(await screen.findByLabelText(/^correo$/i), "worker@demo.test");
    await user.type(screen.getByLabelText(/^contraseña$/i), "short");
    await user.selectOptions(screen.getByLabelText(/punto de venta/i), "Agencia Lima");
    await user.click(screen.getByRole("button", { name: /crear trabajador/i }));

    expect(await screen.findByText(/al menos 12 caracteres/i)).toBeVisible();
    expect(calls.some((c) => c.method === "POST")).toBe(false);
  });

  it("creates the worker in the session organization without sending it", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [listPath]: { status: 200, body: [posA, posB] },
      [usersPath]: { status: 200, body: [] },
      [createPath]: (body) => ({
        status: 201,
        body: { id: "01a20917-b000-7000-8000-0000000000aa", organization_id: ORG_ID, role: "worker", ...(body as object) },
      }),
    });
    const { user } = renderApp("/workers");

    await user.click(await screen.findByRole("button", { name: /nuevo trabajador/i }));
    await user.type(await screen.findByLabelText(/^correo$/i), "worker@demo.test");
    await user.type(screen.getByLabelText(/^contraseña$/i), "worker-password-1");
    await user.selectOptions(screen.getByLabelText(/punto de venta/i), "Agencia Norte");
    await fillProfile(user);
    await user.click(screen.getByRole("button", { name: /crear trabajador/i }));

    expect(await screen.findByRole("status")).toHaveTextContent(/trabajador worker@demo\.test creado/i);
    const post = calls.find((c) => c.method === "POST");
    expect(post?.path).toBe(`/v1/organizations/${ORG_ID}/workers`);
    expect(post?.body).toEqual({
      email: "worker@demo.test",
      password: "worker-password-1",
      point_of_sale_id: POS_B,
      ...profile,
    });
  });

  it("explains a conflict when the email is already registered", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [listPath]: { status: 200, body: [posA] },
      [usersPath]: { status: 200, body: [] },
      [createPath]: { status: 409, body: { error: "conflict" } },
    });
    const { user } = renderApp("/workers");

    await user.click(await screen.findByRole("button", { name: /nuevo trabajador/i }));
    await user.type(await screen.findByLabelText(/^correo$/i), "worker@demo.test");
    await user.type(screen.getByLabelText(/^contraseña$/i), "worker-password-1");
    await user.selectOptions(screen.getByLabelText(/punto de venta/i), "Agencia Lima");
    await fillProfile(user);
    await user.click(screen.getByRole("button", { name: /crear trabajador/i }));

    expect(await screen.findByRole("alert")).toHaveTextContent(/ya existe un usuario con ese correo/i);
  });

  it("requires the worker's names, DNI and phone", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [listPath]: { status: 200, body: [posA] },
      [usersPath]: { status: 200, body: [] },
    });
    const { user } = renderApp("/workers");

    await user.click(await screen.findByRole("button", { name: /nuevo trabajador/i }));
    await user.type(await screen.findByLabelText(/^correo$/i), "worker@demo.test");
    await user.type(screen.getByLabelText(/^contraseña$/i), "worker-password-1");
    await user.selectOptions(screen.getByLabelText(/punto de venta/i), "Agencia Lima");
    await user.type(screen.getByLabelText(/^dni$/i), "1234567");
    await user.click(screen.getByRole("button", { name: /crear trabajador/i }));

    expect(await screen.findByText(/ingresa los nombres/i)).toBeVisible();
    expect(screen.getByText(/ingresa los apellidos/i)).toBeVisible();
    expect(screen.getByText(/el dni tiene 8 dígitos/i)).toBeVisible();
    expect(screen.getByText(/ingresa un teléfono/i)).toBeVisible();
    expect(calls.some((c) => c.method === "POST")).toBe(false);
  });

  it("explains a DNI already used in the organization", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [listPath]: { status: 200, body: [posA] },
      [usersPath]: { status: 200, body: [] },
      [createPath]: { status: 409, body: { error: "dni_taken" } },
    });
    const { user } = renderApp("/workers");

    await user.click(await screen.findByRole("button", { name: /nuevo trabajador/i }));
    await user.type(await screen.findByLabelText(/^correo$/i), "worker@demo.test");
    await user.type(screen.getByLabelText(/^contraseña$/i), "worker-password-1");
    await user.selectOptions(screen.getByLabelText(/punto de venta/i), "Agencia Lima");
    await fillProfile(user);
    await user.click(screen.getByRole("button", { name: /crear trabajador/i }));

    expect(await screen.findByRole("alert")).toHaveTextContent(/ya existe un usuario con ese dni/i);
  });
});

describe("WorkersPage list", () => {
  it("lists the organization's workers with their point of sale", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [listPath]: { status: 200, body: [posA, posB] },
      [`GET /v1/organizations/${ORG_ID}/users`]: { status: 200, body: [worker, ownerUser] },
    });
    renderApp("/workers");

    const row = await screen.findByRole("row", { name: /ana quispe/i });
    expect(within(row).getByRole("link", { name: "Ana Quispe" })).toHaveAttribute("href", `/workers/${worker.id}`);
    expect(within(row).getByText("Agencia Lima")).toBeVisible();
    expect(screen.queryByRole("row", { name: /owner@demo\.test/i })).toBeNull(); // only workers
  });
});

const ownerUser = { ...worker, id: "01a20917-b000-7000-8000-000000000001", email: "owner@demo.test", role: "owner", point_of_sale_id: null };

describe("WorkersPage for the admin", () => {
  it("lists an organization's workers without linking to the owner's worker page", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: adminPrincipal },
      [listPath]: { status: 200, body: [posA] },
      [`GET /v1/organizations/${ORG_ID}/users`]: { status: 200, body: [worker] },
    });
    renderApp(`/organizations/${ORG_ID}/workers`);

    const row = await screen.findByRole("row", { name: /ana quispe/i });
    expect(within(row).queryByRole("link")).toBeNull(); // /workers/:id is the owner's route
  });
});
