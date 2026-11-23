/// <reference types="vitest/config" />
import react from "@vitejs/plugin-react";
import { defineConfig, loadEnv } from "vite";
import { configDefaults } from "vitest/config";

export default defineConfig(({ mode }) => ({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      "/v1": loadEnv(mode, ".", "").API_PROXY_TARGET || "http://localhost:8080",
    },
  },
  test: {
    environment: "jsdom",
    setupFiles: ["./src/test/setup.ts"],
    // e2e/ holds Playwright specs, run with `pnpm e2e` against the Compose stack.
    exclude: [...configDefaults.exclude, "e2e/**"],
  },
}));
