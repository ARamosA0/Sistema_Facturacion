import { z } from "zod";
import {
  createdOrganizationSchema,
  departureSchema,
  errorBodySchema,
  organizationSchema,
  pointOfSaleSchema,
  principalSchema,
  routeSchema,
  userSchema,
} from "./schemas";

/** The server answered with an error status. */
export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly field?: string;

  constructor(status: number, code: string, field?: string) {
    super(`API error ${status}: ${code}`);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.field = field;
  }
}

/** The server answered successfully with data that breaks the contract. */
export class ContractError extends Error {
  constructor(endpoint: string) {
    super(`Unexpected response from ${endpoint}`);
    this.name = "ContractError";
  }
}

async function request<T>(method: string, path: string, schema: z.ZodType<T> | null, body?: unknown): Promise<T> {
  const headers: Record<string, string> = { Accept: "application/json" };
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const res = await fetch(path, {
    method,
    credentials: "same-origin",
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  });

  if (!res.ok) {
    const parsed = errorBodySchema.safeParse(await res.json().catch(() => null));
    throw new ApiError(res.status, parsed.success ? parsed.data.error : "unknown", parsed.data?.field);
  }
  if (schema === null) return undefined as T;
  const parsed = schema.safeParse(await res.json().catch(() => undefined));
  if (!parsed.success) throw new ContractError(`${method} ${path}`);
  return parsed.data;
}

const id = encodeURIComponent;

export interface CreateOrganizationInput {
  legal_name: string;
  tax_id: string | null;
  owner: { email: string; password: string };
}

export interface CreateWorkerInput {
  email: string;
  password: string;
  point_of_sale_id: string;
}

export interface CreateDepartureInput {
  route_id: string;
  departure_at: string; // ISO 8601
  fare_amount: number; // céntimos
  capacity: number;
}

export const api = {
  me: () => request("GET", "/v1/me", principalSchema),
  signIn: (email: string, password: string) =>
    request("POST", "/v1/auth/sign-in", principalSchema, { email, password }),
  signOut: () => request("POST", "/v1/auth/sign-out", null),

  listOrganizations: () => request("GET", "/v1/organizations", z.array(organizationSchema)),
  createOrganization: (input: CreateOrganizationInput) =>
    request("POST", "/v1/organizations", createdOrganizationSchema, input),
  getOrganization: (orgId: string) => request("GET", `/v1/organizations/${id(orgId)}`, organizationSchema),

  listPointsOfSale: (orgId: string) =>
    request("GET", `/v1/organizations/${id(orgId)}/points-of-sale`, z.array(pointOfSaleSchema)),
  createPointOfSale: (orgId: string, name: string) =>
    request("POST", `/v1/organizations/${id(orgId)}/points-of-sale`, pointOfSaleSchema, { name }),
  getPointOfSale: (orgId: string, posId: string) =>
    request("GET", `/v1/organizations/${id(orgId)}/points-of-sale/${id(posId)}`, pointOfSaleSchema),

  createWorker: (orgId: string, input: CreateWorkerInput) =>
    request("POST", `/v1/organizations/${id(orgId)}/workers`, userSchema, input),

  listRoutes: (orgId: string) => request("GET", `/v1/organizations/${id(orgId)}/routes`, z.array(routeSchema)),
  createRoute: (orgId: string, origin: string, destination: string) =>
    request("POST", `/v1/organizations/${id(orgId)}/routes`, routeSchema, { origin, destination }),

  listDepartures: (orgId: string) =>
    request("GET", `/v1/organizations/${id(orgId)}/departures`, z.array(departureSchema)),
  createDeparture: (orgId: string, input: CreateDepartureInput) =>
    request("POST", `/v1/organizations/${id(orgId)}/departures`, departureSchema, input),
};

/** User-facing (Spanish) message for an API failure; `overrides` maps error codes. */
export function errorMessage(err: unknown, overrides: Record<string, string> = {}): string {
  if (err instanceof ApiError) {
    if (overrides[err.code]) return overrides[err.code];
    switch (err.code) {
      case "forbidden":
        return "No tienes permiso para esta acción.";
      case "not_found":
        return "No se encontró el recurso solicitado.";
      case "conflict":
        return "Ya existe un registro con esos datos.";
      case "validation_failed":
        return `Revisa el campo ${err.field ?? "indicado"}.`;
      default:
        return "Ocurrió un error inesperado. Inténtalo de nuevo.";
    }
  }
  if (err instanceof ContractError) return "El servidor respondió con datos inesperados.";
  return "No se pudo conectar con el servidor.";
}
