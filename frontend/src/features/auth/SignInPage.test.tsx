import { screen, waitFor } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi, unauthenticated } from "../../test/api";
import { organization, ownerPrincipal, posA, workerPrincipal, adminPrincipal, ORG_ID, POS_A } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";

useTestCleanup();

describe("SignInPage", () => {
  it("sends an owner to organization administration", async () => {
    const calls = mockApi({
      "GET /v1/me": unauthenticated,
      "POST /v1/auth/sign-in": { status: 200, body: ownerPrincipal },
      [`GET /v1/organizations/${ORG_ID}`]: { status: 200, body: organization },
      [`GET /v1/organizations/${ORG_ID}/points-of-sale`]: { status: 200, body: [posA] },
      [`GET /v1/organizations/${ORG_ID}/reports/business-days`]: { status: 200, body: [] },
    });
    const { router, user } = renderApp("/sign-in");

    await user.type(await screen.findByLabelText(/^correo$/i), "owner@demo.test");
    await user.type(screen.getByLabelText(/^contraseña$/i), "owner-password-1");
    await user.click(screen.getByRole("button", { name: /ingresar/i }));

    expect(await screen.findByRole("heading", { name: /^hoy$/i })).toBeVisible();
    expect(await screen.findByText("Transportes Demo SAC")).toBeVisible();
    expect(router.state.location.pathname).toBe("/today");
    expect(calls.find((c) => c.method === "POST")?.body).toEqual({
      email: "owner@demo.test",
      password: "owner-password-1",
    });
  });

  it("sends an admin to the organizations list", async () => {
    mockApi({
      "GET /v1/me": unauthenticated,
      "POST /v1/auth/sign-in": { status: 200, body: adminPrincipal },
      "GET /v1/organizations": { status: 200, body: [organization] },
    });
    const { router, user } = renderApp("/sign-in");

    await user.type(await screen.findByLabelText(/^correo$/i), "admin@local.test");
    await user.type(screen.getByLabelText(/^contraseña$/i), "local-admin-password");
    await user.click(screen.getByRole("button", { name: /ingresar/i }));

    expect(await screen.findByRole("heading", { name: /^organizaciones$/i })).toBeVisible();
    expect(router.state.location.pathname).toBe("/organizations");
  });

  it("shows one generic error for invalid credentials", async () => {
    mockApi({
      "GET /v1/me": unauthenticated,
      "POST /v1/auth/sign-in": { status: 401, body: { error: "invalid_credentials" } },
    });
    const { router, user } = renderApp("/sign-in");

    await user.type(await screen.findByLabelText(/^correo$/i), "owner@demo.test");
    await user.type(screen.getByLabelText(/^contraseña$/i), "wrong-password");
    await user.click(screen.getByRole("button", { name: /ingresar/i }));

    expect(await screen.findByRole("alert")).toHaveTextContent(/correo o contraseña incorrectos/i);
    expect(router.state.location.pathname).toBe("/sign-in");
  });

  it("validates the form before calling the API", async () => {
    const calls = mockApi({ "GET /v1/me": unauthenticated });
    const { user } = renderApp("/sign-in");

    await user.type(await screen.findByLabelText(/^correo$/i), "not-an-email");
    await user.click(screen.getByRole("button", { name: /ingresar/i }));

    expect(await screen.findByText(/ingresa un correo válido/i)).toBeVisible();
    expect(screen.getByText(/ingresa tu contraseña/i)).toBeVisible();
    expect(calls.some((c) => c.method === "POST")).toBe(false);
  });

  it("redirects an already authenticated worker to sales", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: workerPrincipal },
      [`GET /v1/organizations/${ORG_ID}/points-of-sale/${POS_A}`]: { status: 200, body: posA },
    });
    const { router } = renderApp("/sign-in");

    expect(await screen.findByRole("heading", { name: /^vender pasajes$/i })).toBeVisible();
    await waitFor(() => expect(router.state.location.pathname).toBe("/sales"));
    expect(await screen.findByText(/agencia lima/i)).toBeVisible();
  });
});
