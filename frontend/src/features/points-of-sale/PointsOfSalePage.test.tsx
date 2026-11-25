import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi } from "../../test/api";
import { ORG_ID, ownerPrincipal, posA, posB } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";

useTestCleanup();

describe("PointsOfSalePage", () => {
  it("lists points of sale and creates a new one", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET /v1/organizations/${ORG_ID}/points-of-sale`]: (_body, n) => ({ status: 200, body: n === 0 ? [posA] : [posA, posB] }),
      [`POST /v1/organizations/${ORG_ID}/points-of-sale`]: { status: 201, body: posB },
    });
    const { user } = renderApp("/points-of-sale");

    expect(await screen.findByText("Agencia Lima")).toBeVisible();
    await user.click(screen.getByRole("button", { name: /nuevo punto de venta/i }));
    await user.type(screen.getByLabelText(/^nombre$/i), "Agencia Norte");
    await user.click(screen.getByRole("button", { name: /crear punto de venta/i }));

    expect(await screen.findByText("Agencia Norte")).toBeVisible();
    expect(calls.find((c) => c.method === "POST")?.body).toEqual({ name: "Agencia Norte" });
  });
});
