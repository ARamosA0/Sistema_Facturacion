import { afterEach, describe, expect, it, vi } from "vitest";
import { mockApi } from "../../test/api";
import { ownerPrincipal } from "../../test/fixtures";
import { ApiError, ContractError, api } from "./client";

afterEach(() => vi.unstubAllGlobals());

describe("api client", () => {
  it("rejects responses that break the contract", async () => {
    mockApi({ "GET /v1/me": { status: 200, body: { ...ownerPrincipal, role: "superuser" } } });
    await expect(api.me()).rejects.toBeInstanceOf(ContractError);
  });

  it("maps error bodies to ApiError with status, code and field", async () => {
    mockApi({ "POST /v1/organizations": { status: 422, body: { error: "validation_failed", field: "owner.email" } } });
    const err = await api
      .createOrganization({ legal_name: "X", tax_id: null, owner: { email: "x", password: "y" } })
      .catch((e: unknown) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect(err).toMatchObject({ status: 422, code: "validation_failed", field: "owner.email" });
  });

  it("sends JSON with same-origin credentials only", async () => {
    const calls = mockApi({ "POST /v1/auth/sign-in": { status: 200, body: ownerPrincipal } });
    await api.signIn("owner@demo.test", "owner-password-1");
    const init = calls[0].init;
    expect(init?.credentials).toBe("same-origin");
    expect(new Headers(init?.headers).get("Content-Type")).toBe("application/json");
  });
});
