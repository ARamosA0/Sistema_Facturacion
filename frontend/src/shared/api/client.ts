import { z } from "zod";
import {
  businessDayCloseSchema,
  businessDaySchema,
  businessDaySummarySchema,
  businessDayTotalSchema,
  cashCloseStatusSchema,
  cashSessionReportSchema,
  cashSessionSchema,
  createdOrganizationSchema,
  dailySalesReportSchema,
  dayDetailSchema,
  departureSchema,
  driverSchema,
  errorBodySchema,
  managedUserSchema,
  organizationSchema,
  pointOfSaleSchema,
  principalSchema,
  routeSchema,
  saleSchema,
  sellableDepartureSchema,
  userDetailSchema,
  userSchema,
  issuanceSchema,
  paymentOrderSchema,
  fiscalDocumentSchema,
  fiscalDocumentRowSchema,
  subscriptionPlanSchema,
  subscriptionSchema,
  paymentOrderRowSchema,
  fiscalSettingSchema,
  fiscalIssuersSchema,
  paymentProvidersSchema,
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

async function request<T>(
  method: string,
  path: string,
  schema: z.ZodType<T> | null,
  body?: unknown,
  extraHeaders: Record<string, string> = {},
): Promise<T> {
  const headers: Record<string, string> = { Accept: "application/json", ...extraHeaders };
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

export interface Profile {
  first_name: string | null;
  last_name: string | null;
  dni: string | null;
  phone: string | null;
}

export interface CreateWorkerInput extends Profile {
  email: string;
  password: string;
  point_of_sale_id: string;
}

export interface UpdateUserInput extends Profile {
  point_of_sale_id?: string;
}

/** The organization's commercial and contact data; legal name and RUC only for the admin. */
export interface OrganizationProfileInput {
  legal_name?: string;
  tax_id?: string;
  trade_name: string | null;
  fiscal_address: string | null;
  department: string | null;
  province: string | null;
  district: string | null;
  ubigeo: string | null;
  phone: string | null;
  contact_email: string | null;
}

export interface DriverInput {
  first_name: string;
  last_name: string;
  dni: string;
  phone: string;
  license_number: string;
  license_category: string;
  license_expires_on: string; // YYYY-MM-DD
}

export interface CreateDepartureInput {
  route_id: string;
  departure_at: string; // ISO 8601
  fare_amount: number; // céntimos
  capacity: number;
}

export interface RecordSaleInput {
  cash_session_id: string;
  departure_id: string;
  passenger_count: number;
  /** Cash unless "yape_plin", which leaves the sale pending its payment order. */
  payment_method?: "cash" | "yape_plin";
  /** Required exactly when the point issues documents (see effectiveIssuance). */
  fiscal_issue_choice?: { kind: "boleta" | "factura"; customer_document: string; customer_name?: string };
}

export const api = {
  me: () => request("GET", "/v1/me", principalSchema),
  signIn: (email: string, password: string) =>
    request("POST", "/v1/auth/sign-in", principalSchema, { email, password }),
  signOut: () => request("POST", "/v1/auth/sign-out", null),
  /** Confirms the password: an admin needs it within 15 minutes to read an organization's sales. */
  reauthenticate: (password: string) => request("POST", "/v1/auth/reauthenticate", null, { password }),

  listOrganizations: () => request("GET", "/v1/organizations", z.array(organizationSchema)),
  createOrganization: (input: CreateOrganizationInput) =>
    request("POST", "/v1/organizations", createdOrganizationSchema, input),
  getOrganization: (orgId: string) => request("GET", `/v1/organizations/${id(orgId)}`, organizationSchema),
  updateOrganization: (orgId: string, input: OrganizationProfileInput) =>
    request("PATCH", `/v1/organizations/${id(orgId)}`, organizationSchema, input),

  listPointsOfSale: (orgId: string) =>
    request("GET", `/v1/organizations/${id(orgId)}/points-of-sale`, z.array(pointOfSaleSchema)),
  createPointOfSale: (orgId: string, name: string) =>
    request("POST", `/v1/organizations/${id(orgId)}/points-of-sale`, pointOfSaleSchema, { name }),
  getPointOfSale: (orgId: string, posId: string) =>
    request("GET", `/v1/organizations/${id(orgId)}/points-of-sale/${id(posId)}`, pointOfSaleSchema),

  createWorker: (orgId: string, input: CreateWorkerInput) =>
    request("POST", `/v1/organizations/${id(orgId)}/workers`, userSchema, input),
  /** Admin only: another owner of the organization. */
  createOwner: (orgId: string, input: Profile & { email: string; password: string }) =>
    request("POST", `/v1/organizations/${id(orgId)}/owners`, managedUserSchema, input),
  /** The organization's users, or one point of sale's. */
  listUsers: (orgId: string, pointOfSaleId?: string) => {
    const query = pointOfSaleId ? `?${new URLSearchParams({ point_of_sale_id: pointOfSaleId })}` : "";
    return request("GET", `/v1/organizations/${id(orgId)}/users${query}`, z.array(managedUserSchema));
  },
  getUser: (orgId: string, userId: string) =>
    request("GET", `/v1/organizations/${id(orgId)}/users/${id(userId)}`, userDetailSchema),
  updateUser: (orgId: string, userId: string, input: UpdateUserInput) =>
    request("PATCH", `/v1/organizations/${id(orgId)}/users/${id(userId)}`, managedUserSchema, input),
  deactivateUser: (orgId: string, userId: string) =>
    request("POST", `/v1/organizations/${id(orgId)}/users/${id(userId)}/deactivate`, managedUserSchema),
  reactivateUser: (orgId: string, userId: string) =>
    request("POST", `/v1/organizations/${id(orgId)}/users/${id(userId)}/reactivate`, managedUserSchema),

  listRoutes: (orgId: string) => request("GET", `/v1/organizations/${id(orgId)}/routes`, z.array(routeSchema)),
  createRoute: (orgId: string, origin: string, destination: string) =>
    request("POST", `/v1/organizations/${id(orgId)}/routes`, routeSchema, { origin, destination }),

  listDepartures: (orgId: string) =>
    request("GET", `/v1/organizations/${id(orgId)}/departures`, z.array(departureSchema)),
  createDeparture: (orgId: string, input: CreateDepartureInput) =>
    request("POST", `/v1/organizations/${id(orgId)}/departures`, departureSchema, input),
  listDrivers: (orgId: string) => request("GET", `/v1/organizations/${id(orgId)}/drivers`, z.array(driverSchema)),
  createDriver: (orgId: string, input: DriverInput) =>
    request("POST", `/v1/organizations/${id(orgId)}/drivers`, driverSchema, input),
  /** Replaces the driver's data; active false keeps it out of new assignments. */
  updateDriver: (orgId: string, driverId: string, input: DriverInput & { active: boolean }) =>
    request("PATCH", `/v1/organizations/${id(orgId)}/drivers/${id(driverId)}`, driverSchema, input),
  departureDrivers: (orgId: string, departureId: string) =>
    request("GET", `/v1/organizations/${id(orgId)}/departures/${id(departureId)}/drivers`, z.array(driverSchema)),
  assignDriver: (orgId: string, departureId: string, driverId: string) =>
    request("PUT", `/v1/organizations/${id(orgId)}/departures/${id(departureId)}/drivers/${id(driverId)}`, null),
  unassignDriver: (orgId: string, departureId: string, driverId: string) =>
    request("DELETE", `/v1/organizations/${id(orgId)}/departures/${id(departureId)}/drivers/${id(driverId)}`, null),
  sellableDepartures: (orgId: string) =>
    request("GET", `/v1/organizations/${id(orgId)}/departures/sellable`, z.array(sellableDepartureSchema)),

  /** The open business day of the worker's point of sale, or null before "Abrir día". */
  currentBusinessDay: (orgId: string) =>
    nullIfNotFound(request("GET", `/v1/organizations/${id(orgId)}/business-days/current`, businessDaySchema)),
  openBusinessDay: (orgId: string) =>
    request("POST", `/v1/organizations/${id(orgId)}/business-days`, businessDaySchema),
  /** The Z close, confirmed with the worker's password; it requires every register of the day to have its X close. */
  closeBusinessDay: (orgId: string, dayId: string, password: string) =>
    request("POST", `/v1/organizations/${id(orgId)}/business-days/${id(dayId)}/close`, businessDayCloseSchema, { password }),
  businessDayReportStatus: (orgId: string, dayId: string) =>
    request("GET", `/v1/organizations/${id(orgId)}/business-days/${id(dayId)}/report`, cashCloseStatusSchema),
  /** Business days, newest first; the owner may narrow them to one point of sale. */
  businessDays: (orgId: string, pointOfSaleId?: string) => {
    const query = pointOfSaleId ? `?${new URLSearchParams({ point_of_sale_id: pointOfSaleId })}` : "";
    return request("GET", `/v1/organizations/${id(orgId)}/reports/business-days${query}`, z.array(businessDaySummarySchema));
  },

  /** Business days with what each sold, newest first, of every point or one. */
  businessDayTotals: (orgId: string, pointOfSaleId?: string) => {
    const query = pointOfSaleId ? `?${new URLSearchParams({ point_of_sale_id: pointOfSaleId })}` : "";
    return request("GET", `/v1/organizations/${id(orgId)}/reports/business-days${query}`, z.array(businessDayTotalSchema));
  },
  /** One business day with every register, open or closed. */
  dayDetail: (orgId: string, dayId: string) =>
    request("GET", `/v1/organizations/${id(orgId)}/reports/business-days/${id(dayId)}`, dayDetailSchema),

  /** The open session of the worker's point of sale, or null when the register is closed. */
  currentCashSession: (orgId: string) =>
    nullIfNotFound(request("GET", `/v1/organizations/${id(orgId)}/cash-sessions/current`, cashSessionSchema)),
  openCashSession: (orgId: string, openingAmount: number) =>
    request("POST", `/v1/organizations/${id(orgId)}/cash-sessions`, cashSessionSchema, { opening_amount: openingAmount }),
  /** The X close, confirmed with the password of whoever closes it. */
  closeCashSession: (orgId: string, sessionId: string, declaredAmount: number, password: string) =>
    request("POST", `/v1/organizations/${id(orgId)}/cash-sessions/${id(sessionId)}/close`, cashSessionSchema, {
      declared_amount: declaredAmount,
      password,
    }),
  cashCloseStatus: (orgId: string, sessionId: string) =>
    request("GET", `/v1/organizations/${id(orgId)}/cash-sessions/${id(sessionId)}/report`, cashCloseStatusSchema),
  /** Navigating here redirects to a short-lived signed link to the stored PDF. */
  documentDownloadUrl: (orgId: string, documentId: string) =>
    `/v1/organizations/${id(orgId)}/documents/${id(documentId)}/download`,

  // Integrations (owner): credentials are sent, never read back.
  listFiscalSettings: (orgId: string) =>
    request("GET", `/v1/organizations/${id(orgId)}/fiscal-settings`, z.array(fiscalSettingSchema)),
  setFiscalSetting: (orgId: string, pointOfSaleId: string | null, issueEnabled: boolean) =>
    request("PUT", `/v1/organizations/${id(orgId)}/fiscal-settings`, fiscalSettingSchema, {
      point_of_sale_id: pointOfSaleId,
      issue_enabled: issueEnabled,
    }),
  listFiscalIssuers: (orgId: string) => request("GET", `/v1/organizations/${id(orgId)}/fiscal-issuers`, fiscalIssuersSchema),
  configureFiscalIssuer: (orgId: string, provider: string, input: { enabled: boolean; priority: number; credentials?: object }) =>
    request("PUT", `/v1/organizations/${id(orgId)}/fiscal-issuers/${encodeURIComponent(provider)}`, z.unknown(), input),
  listPaymentProviders: (orgId: string) =>
    request("GET", `/v1/organizations/${id(orgId)}/passenger-payment-providers`, paymentProvidersSchema),
  configurePaymentProvider: (
    orgId: string,
    provider: string,
    input: { point_of_sale_id: string | null; enabled: boolean; credentials?: object },
  ) => request("PUT", `/v1/organizations/${id(orgId)}/passenger-payment-providers/${encodeURIComponent(provider)}`, z.unknown(), input),

  /** Whether the worker's point can charge Yape/Plin. */
  canCharge: (orgId: string) =>
    request("GET", `/v1/organizations/${id(orgId)}/passenger-payment-providers/effective`, z.object({ available: z.boolean() })),
  startPayment: (orgId: string, saleId: string) =>
    request("POST", `/v1/organizations/${id(orgId)}/sales/${id(saleId)}/payment-order`, paymentOrderSchema),
  paymentOrder: (orgId: string, saleId: string) =>
    request("GET", `/v1/organizations/${id(orgId)}/sales/${id(saleId)}/payment-order`, paymentOrderSchema),
  /** A sale's document; null until the fiscal module creates it. */
  fiscalDocument: (orgId: string, saleId: string) =>
    nullIfNotFound(request("GET", `/v1/organizations/${id(orgId)}/sales/${id(saleId)}/fiscal-document`, fiscalDocumentSchema)),

  /** The platform's plan catalog (admin). */
  listPlans: () => request("GET", "/v1/subscription-plans", z.array(subscriptionPlanSchema)),
  createPlan: (input: { name: string; price_amount: number; max_points_of_sale: number | null }) =>
    request("POST", "/v1/subscription-plans", subscriptionPlanSchema, input),
  setPlanActive: (planId: string, active: boolean) =>
    request("PATCH", `/v1/subscription-plans/${id(planId)}`, subscriptionPlanSchema, { active }),
  /** The organization's subscription, the plans it may choose and its invoices (owner). */
  subscription: (orgId: string) => request("GET", `/v1/organizations/${id(orgId)}/subscription`, subscriptionSchema),
  choosePlan: (orgId: string, planId: string) =>
    request("PUT", `/v1/organizations/${id(orgId)}/subscription/plan`, subscriptionSchema, { plan_id: planId }),
  startSubscriptionCheckout: (orgId: string) =>
    request("POST", `/v1/organizations/${id(orgId)}/subscription/checkout`, z.object({ checkout_url: z.string() })),

  /** The owner's history of a day in Peru (YYYY-MM-DD), newest first. */
  listFiscalDocuments: (orgId: string, date: string) =>
    request("GET", `/v1/organizations/${id(orgId)}/fiscal-documents?date=${encodeURIComponent(date)}`, z.array(fiscalDocumentRowSchema)),
  listPaymentOrders: (orgId: string, date: string) =>
    request("GET", `/v1/organizations/${id(orgId)}/passenger-payment-orders?date=${encodeURIComponent(date)}`, z.array(paymentOrderRowSchema)),

  /** Whether the worker's point issues fiscal documents: its sales then need a boleta or factura choice. */
  effectiveIssuance: (orgId: string) =>
    request("GET", `/v1/organizations/${id(orgId)}/fiscal-settings/effective`, issuanceSchema),
  recordSale: (orgId: string, input: RecordSaleInput, idempotencyKey: string) =>
    request("POST", `/v1/organizations/${id(orgId)}/sales`, saleSchema, input, { "Idempotency-Key": idempotencyKey }),

  /** The worker's own register and its sales: the only report a worker reads. */
  myCashSession: (orgId: string) =>
    request("GET", `/v1/organizations/${id(orgId)}/reports/my-cash-session`, cashSessionReportSchema),
  dailySales: (orgId: string, businessDayId: string) =>
    request(
      "GET",
      `/v1/organizations/${id(orgId)}/reports/daily-sales?${new URLSearchParams({ business_day_id: businessDayId })}`,
      dailySalesReportSchema,
    ),
};

/** null when the server answers 404: nothing is open right now. */
async function nullIfNotFound<T>(response: Promise<T>): Promise<T | null> {
  try {
    return await response;
  } catch (err) {
    if (err instanceof ApiError && err.status === 404) return null;
    throw err;
  }
}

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
      case "insufficient_capacity":
        return "No hay cupos suficientes en esta salida.";
      case "departure_not_sellable":
        return "La salida ya partió o no está disponible para la venta.";
      case "cash_session_closed":
        return "La caja está cerrada. Abre una caja para continuar.";
      case "cash_session_open":
        return "Cierra la caja con el cierre X antes del cierre Z.";
      case "business_day_open":
        return "Ya hay un día operativo abierto en tu punto de venta.";
      case "business_day_not_open":
        return "Abre el día operativo antes de abrir caja.";
      case "business_day_closed":
        return "El día operativo ya está cerrado.";
      case "invalid_password":
        return "La contraseña no es correcta.";
      case "reauthentication_required":
        return "Confirma tu contraseña para continuar.";
      case "driver_not_assignable":
        return "El conductor está inactivo o su licencia vence antes de la salida.";
      case "departure_not_editable":
        return "La salida ya partió o no está programada.";
      case "dni_taken":
        return "Ya existe un usuario con ese DNI en la organización.";
      case "subscription_suspended":
        return "La suscripción de la organización está suspendida: solo se puede consultar hasta que el propietario la pague.";
      case "plan_limit":
        return "El plan de la organización no permite más puntos de venta.";
      case "no_gateway":
        return "La plataforma aún no puede registrar medios de pago. Inténtalo más tarde.";
      default:
        return "Ocurrió un error inesperado. Inténtalo de nuevo.";
    }
  }
  if (err instanceof ContractError) return "El servidor respondió con datos inesperados.";
  return "No se pudo conectar con el servidor.";
}
