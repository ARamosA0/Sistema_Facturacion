import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi } from "../../test/api";
import { ORG_ID, ownerPrincipal } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";

useTestCleanup();

const routesPath = `/v1/organizations/${ORG_ID}/routes`;
const huancayo = { id: "01a209f1-1a29-72d5-adb3-e60b01c19754", organization_id: ORG_ID, origin: "Lima", destination: "Huancayo" };
const ica = { id: "01a209f1-1a29-72d5-adb3-e60b01c19755", organization_id: ORG_ID, origin: "Lima", destination: "Ica" };

describe("RoutesPage", () => {
  it("lists routes and creates a new one", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET ${routesPath}`]: (_body, n) => ({ status: 200, body: n === 0 ? [huancayo] : [huancayo, ica] }),
      [`POST ${routesPath}`]: { status: 201, body: ica },
    });
    const { user } = renderApp("/routes");

    expect(await screen.findByText("Huancayo")).toBeVisible();
    await user.click(screen.getByRole("button", { name: /nueva ruta/i }));
    await user.type(screen.getByLabelText(/^origen$/i), "Lima");
    await user.type(screen.getByLabelText(/^destino$/i), "Ica");
    await user.click(screen.getByRole("button", { name: /crear ruta/i }));

    expect(await screen.findByText("Ica")).toBeVisible();
    expect(calls.find((c) => c.method === "POST")?.body).toEqual({ origin: "Lima", destination: "Ica" });
  });

  it("rejects a destination equal to the origin without calling the API", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET ${routesPath}`]: { status: 200, body: [] },
    });
    const { user } = renderApp("/routes");

    await user.click(await screen.findByRole("button", { name: /nueva ruta/i }));
    await user.type(await screen.findByLabelText(/^origen$/i), "Lima");
    await user.type(screen.getByLabelText(/^destino$/i), " lima ");
    await user.click(screen.getByRole("button", { name: /crear ruta/i }));

    expect(await screen.findByText(/distinto del origen/i)).toBeVisible();
    expect(calls.some((c) => c.method === "POST")).toBe(false);
  });
});
