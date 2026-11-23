import { cleanup, render } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { RouterProvider, createMemoryRouter } from "react-router";
import { afterEach, vi } from "vitest";
import { AppProviders } from "../app/AppProviders";
import { routes } from "../app/routes";

/** Renders the real route tree at `path` with fresh providers. */
export function renderApp(path: string) {
  const router = createMemoryRouter(routes, { initialEntries: [path] });
  const user = userEvent.setup();
  render(
    <AppProviders>
      <RouterProvider router={router} />
    </AppProviders>,
  );
  return { router, user };
}

/** Registers DOM and fetch-mock cleanup for the calling test file. */
export function useTestCleanup() {
  afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
  });
}
