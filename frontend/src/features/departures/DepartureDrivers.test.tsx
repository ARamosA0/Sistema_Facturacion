import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi } from "../../test/api";
import { ORG_ID, ownerPrincipal } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";
import { juan, luis, raul } from "../drivers/fixtures";

useTestCleanup();

const base = `/v1/organizations/${ORG_ID}`;
const route = { id: "01a209f1-1a29-72d5-adb3-e60b01c19754", organization_id: ORG_ID, origin: "Lima", destination: "Huancayo" };
const departure = {
  id: "01a209f1-1a39-7c2f-92fd-0262b1271802",
  organization_id: ORG_ID,
  route_id: route.id,
  departure_at: "2030-01-15T13:30:00Z",
  fare_amount: 4550,
  currency: "PEN",
  capacity: 40,
  sold_count: 12,
  status: "scheduled",
};
const assignment = (driverId: string) => `${base}/departures/${departure.id}/drivers/${driverId}`;

describe("DepartureDrivers", () => {
  it("assigns two drivers to a departure and explains an expired license", async () => {
    const assigned = new Set<string>();
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET ${base}/routes`]: { status: 200, body: [route] },
      [`GET ${base}/departures`]: { status: 200, body: [departure] },
      [`GET ${base}/drivers`]: { status: 200, body: [juan, luis, raul] },
      [`GET ${base}/departures/${departure.id}/drivers`]: () => ({
        status: 200,
        body: [juan, luis].filter((d) => assigned.has(d.id)),
      }),
      [`PUT ${assignment(juan.id)}`]: () => (assigned.add(juan.id), { status: 204 }),
      [`PUT ${assignment(luis.id)}`]: () => (assigned.add(luis.id), { status: 204 }),
      [`PUT ${assignment(raul.id)}`]: { status: 409, body: { error: "driver_not_assignable" } },
    });
    const { user } = renderApp("/departures");

    await user.click(await screen.findByRole("button", { name: /conductores/i }));
    const panel = await screen.findByRole("region", { name: /conductores de la salida/i });
    expect(await within(panel).findByText(/sin conductores asignados/i)).toBeVisible();
    for (const name of ["Juan Pérez", "Luis Pérez"]) {
      await user.selectOptions(within(panel).getByLabelText(/agregar conductor/i), name);
      await user.click(within(panel).getByRole("button", { name: /^asignar$/i }));
      expect(await within(await within(panel).findByRole("list")).findByText(name)).toBeVisible();
    }
    await user.selectOptions(within(panel).getByLabelText(/agregar conductor/i), "Raúl Pérez");
    await user.click(within(panel).getByRole("button", { name: /^asignar$/i }));
    expect(await within(panel).findByRole("alert")).toHaveTextContent(/licencia vence antes de la salida/i);
    expect(calls.filter((c) => c.method === "PUT")).toHaveLength(3);
  });
});
