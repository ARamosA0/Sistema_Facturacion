import { fireEvent, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { mockApi } from "../../test/api";
import { ORG_ID, ownerPrincipal } from "../../test/fixtures";
import { renderApp, useTestCleanup } from "../../test/render";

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

// datetime-local is set directly: user-event only types into date and time inputs.
function setDepartureAt(value: string) {
  fireEvent.change(screen.getByLabelText(/fecha y hora de salida/i), { target: { value } });
}

describe("DeparturesPage", () => {
  it("schedules a departure in céntimos and shows its availability", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET ${base}/routes`]: { status: 200, body: [route] },
      [`GET ${base}/departures`]: (_body, n) => ({ status: 200, body: n === 0 ? [] : [departure] }),
      [`POST ${base}/departures`]: { status: 201, body: departure },
    });
    const { user } = renderApp("/departures");

    await user.click(await screen.findByRole("button", { name: /nueva salida/i }));
    await screen.findByRole("option", { name: "Lima → Huancayo" });
    await user.selectOptions(screen.getByLabelText(/^ruta$/i), "Lima → Huancayo");
    setDepartureAt("2030-01-15T08:30");
    await user.type(screen.getByLabelText(/tarifa/i), "45.50");
    await user.type(screen.getByLabelText(/capacidad/i), "40");
    await user.click(screen.getByRole("button", { name: /programar salida/i }));

    const row = (await screen.findByText("S/ 45.50")).closest("tr")!;
    expect(within(row).getByText("Lima → Huancayo")).toBeVisible();
    expect(within(row).getByText("28")).toBeVisible(); // available = 40 - 12
    expect(calls.find((c) => c.method === "POST")?.body).toEqual({
      route_id: route.id,
      departure_at: new Date("2030-01-15T08:30").toISOString(),
      fare_amount: 4550,
      capacity: 40,
    });
  });

  it("rejects a past date and zero capacity without calling the API", async () => {
    const calls = mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET ${base}/routes`]: { status: 200, body: [route] },
      [`GET ${base}/departures`]: { status: 200, body: [] },
    });
    const { user } = renderApp("/departures");

    await user.click(await screen.findByRole("button", { name: /nueva salida/i }));
    await screen.findByRole("option", { name: "Lima → Huancayo" });
    await user.selectOptions(screen.getByLabelText(/^ruta$/i), "Lima → Huancayo");
    setDepartureAt("2020-01-15T08:30");
    await user.type(screen.getByLabelText(/tarifa/i), "45");
    await user.type(screen.getByLabelText(/capacidad/i), "0");
    await user.click(screen.getByRole("button", { name: /programar salida/i }));

    expect(await screen.findByText(/la salida debe ser futura/i)).toBeVisible();
    expect(screen.getByText(/capacidad entre 1 y 1000/i)).toBeVisible();
    expect(calls.some((c) => c.method === "POST")).toBe(false);
  });
});

describe("DeparturesPage panel", () => {
  it("keeps the form closed until asked, then closes it with Escape and returns focus", async () => {
    mockApi({
      "GET /v1/me": { status: 200, body: ownerPrincipal },
      [`GET ${base}/routes`]: { status: 200, body: [route] },
      [`GET ${base}/departures`]: { status: 200, body: [departure] },
    });
    const { user } = renderApp("/departures");

    const open = await screen.findByRole("button", { name: /nueva salida/i });
    expect(screen.queryByRole("button", { name: /programar salida/i })).toBeNull(); // the list leads
    await user.click(open);
    const panel = screen.getByRole("dialog", { name: /nueva salida/i });
    expect(within(panel).getByLabelText(/^ruta$/i)).toHaveFocus();
    await user.keyboard("{Escape}");

    expect(screen.queryByRole("dialog")).toBeNull();
    expect(open).toHaveFocus();
  });
});
