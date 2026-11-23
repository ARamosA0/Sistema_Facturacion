import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { App } from "./App";

describe("App", () => {
  it("renders the sign-in route", async () => {
    render(<App />);
    expect(await screen.findByRole("heading", { name: /iniciar sesión/i })).toBeVisible();
  });
});
