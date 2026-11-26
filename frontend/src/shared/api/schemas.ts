import { z } from "zod";

// Runtime contract of api/openapi/v1.yaml. Every response is validated here.
export const roleSchema = z.enum(["admin", "owner", "worker"]);

export const principalSchema = z.object({
  user_id: z.uuid(),
  role: roleSchema,
  organization_id: z.uuid().nullable(),
  point_of_sale_id: z.uuid().nullable(),
});

// Profile fields the API always sends; absent counts as null (older fixtures and responses).
const optionalText = z.string().nullable().default(null);

export const organizationSchema = z.object({
  id: z.uuid(),
  legal_name: z.string(),
  tax_id: z.string().nullable(),
  trade_name: optionalText,
  fiscal_address: optionalText,
  department: optionalText,
  province: optionalText,
  district: optionalText,
  ubigeo: optionalText,
  phone: optionalText,
  contact_email: optionalText,
});

export const pointOfSaleSchema = z.object({
  id: z.uuid(),
  organization_id: z.uuid(),
  name: z.string(),
});

export const userSchema = z.object({
  id: z.uuid(),
  organization_id: z.uuid().nullable(),
  email: z.string(),
  role: roleSchema,
  point_of_sale_id: z.uuid().nullable(),
});

/** A user as owners and admins manage it: its profile and whether it may sign in. */
export const managedUserSchema = userSchema.extend({
  first_name: z.string().nullable(),
  last_name: z.string().nullable(),
  dni: z.string().nullable(),
  phone: z.string().nullable(),
  status: z.enum(["active", "inactive"]),
  created_at: z.iso.datetime({ offset: true }),
  deactivated_at: z.iso.datetime({ offset: true }).nullable(),
});

export const userDetailSchema = managedUserSchema.extend({ has_open_cash_session: z.boolean() });

export const createdOrganizationSchema = z.object({
  organization: organizationSchema,
  owner: userSchema,
});

export const routeSchema = z.object({
  id: z.uuid(),
  organization_id: z.uuid(),
  origin: z.string(),
  destination: z.string(),
});

export const departureSchema = z.object({
  id: z.uuid(),
  organization_id: z.uuid(),
  route_id: z.uuid(),
  departure_at: z.iso.datetime({ offset: true }),
  fare_amount: z.int(), // céntimos
  currency: z.literal("PEN"),
  capacity: z.int(),
  sold_count: z.int(),
  status: z.enum(["scheduled", "cancelled"]),
});

export const sellableDepartureSchema = departureSchema.extend({
  origin: z.string(),
  destination: z.string(),
});

const timestamp = z.iso.datetime({ offset: true });

export const cashSessionSchema = z.object({
  id: z.uuid(),
  organization_id: z.uuid(),
  point_of_sale_id: z.uuid(),
  opened_by: z.uuid(),
  opening_amount: z.int(), // céntimos
  currency: z.literal("PEN"),
  status: z.enum(["open", "closed"]),
  opened_at: timestamp,
  closed_at: timestamp.nullable(),
  // Set at close; difference = declared - expected (negative: shortage).
  expected_amount: z.int().nullable(),
  declared_amount: z.int().nullable(),
  difference_amount: z.int().nullable(),
  // The register's Yape/Plin sales, set at close (null while open and in older responses).
  digital_sales_amount: z.int().nullable().default(null),
});

export const businessDaySchema = z.object({
  id: z.uuid(),
  organization_id: z.uuid(),
  point_of_sale_id: z.uuid(),
  status: z.enum(["open", "closed"]),
  opened_by: z.uuid(),
  opened_at: timestamp,
  closed_by: z.uuid().nullable(),
  closed_at: timestamp.nullable(),
});

// Z close: the day's X closes (opening order) and their sums, in céntimos.
const shiftCloseSchema = z.object({
  cash_session_id: z.uuid(),
  opened_by: z.uuid(),
  opened_at: timestamp,
  closed_at: timestamp,
  opening_amount: z.int(),
  cash_sales_amount: z.int(),
  expected_amount: z.int(),
  declared_amount: z.int(),
  difference_amount: z.int(),
  sales_count: z.int(),
  passenger_count: z.int(),
});

export const businessDayCloseSchema = shiftCloseSchema
  .omit({ cash_session_id: true, opening_amount: true })
  .extend({
    business_day_id: z.uuid(),
    point_of_sale_id: z.uuid(),
    closed_by: z.uuid(),
    shifts: z.array(shiftCloseSchema),
    currency: z.literal("PEN"),
  });

export const businessDaySummarySchema = businessDaySchema.omit({ organization_id: true });
/** A day as the owner's table lists it, with what it sold (céntimos). */
export const businessDayTotalSchema = businessDaySummarySchema.extend({ total_amount: z.int() });

export const licenseCategories = ["A-I", "A-IIa", "A-IIb", "A-IIIa", "A-IIIb", "A-IIIc"] as const;

export const driverSchema = z.object({
  id: z.uuid(),
  organization_id: z.uuid(),
  first_name: z.string(),
  last_name: z.string(),
  dni: z.string(),
  license_number: z.string(),
  license_category: z.enum(licenseCategories),
  license_expires_on: z.iso.date(),
  phone: z.string(),
  active: z.boolean(),
});

export const saleSchema = z.object({
  id: z.uuid(),
  organization_id: z.uuid(),
  cash_session_id: z.uuid(),
  point_of_sale_id: z.uuid(),
  seller_id: z.uuid(),
  departure_id: z.uuid(),
  passenger_count: z.int(),
  unit_fare_amount: z.int(),
  total_amount: z.int(),
  currency: z.literal("PEN"),
  payment_method: z.enum(["cash", "yape_plin"]),
  status: z.enum(["confirmed", "pending_payment", "expired"]),
  created_at: timestamp,
  // The fiscal choice fixed at the sale; null when its point does not issue documents.
  fiscal_kind: z.enum(["boleta", "factura"]).nullable().default(null),
  customer_document: z.string().nullable().default(null),
});

export const issuanceSchema = z.object({ issue_enabled: z.boolean() });

export const paymentOrderSchema = z.object({
  id: z.uuid(),
  sale_id: z.uuid(),
  provider: z.string(),
  provider_reference: z.string(),
  amount: z.int(),
  currency: z.literal("PEN"),
  status: z.enum(["pending", "paid", "paid_after_expiry"]),
  expires_at: z.iso.datetime({ offset: true }),
  payment_url: z.string(),
  qr_data: z.string(),
});

export const fiscalDocumentSchema = z.object({
  kind: z.enum(["boleta", "factura"]),
  series: z.string(),
  number: z.int(),
  status: z.enum(["pending_issue", "retry_scheduled", "accepted", "rejected"]),
});

// The owner's history of a day: every document and every Yape/Plin order (céntimos).
export const fiscalDocumentRowSchema = fiscalDocumentSchema.extend({
  id: z.uuid(),
  sale_id: z.uuid(),
  point_of_sale_id: z.uuid(),
  customer_document: z.string(),
  customer_name: z.string().nullable(),
  total_amount: z.int(),
  issued_at: timestamp,
  rejection_reason: z.string().nullable(),
});
export const paymentOrderRowSchema = paymentOrderSchema.omit({ payment_url: true, qr_data: true, expires_at: true }).extend({
  point_of_sale_id: z.uuid(),
  created_at: timestamp,
  expires_at: timestamp,
  paid_at: timestamp.nullable(),
});

const integrationTime = z.iso.datetime({ offset: true });
export const fiscalSettingSchema = z.object({
  point_of_sale_id: z.uuid().nullable(),
  issue_enabled: z.boolean(),
  updated_at: integrationTime,
});
export const fiscalIssuersSchema = z.object({
  available: z.array(z.string()),
  configured: z.array(z.object({ provider: z.string(), enabled: z.boolean(), priority: z.int(), updated_at: integrationTime })),
});
export const paymentProvidersSchema = z.object({
  available: z.array(z.string()),
  configured: z.array(
    z.object({ provider: z.string(), point_of_sale_id: z.uuid().nullable(), enabled: z.boolean(), updated_at: integrationTime }),
  ),
});

// The platform subscription (céntimos per month); max_points_of_sale null: no limit.
export const subscriptionPlanSchema = z.object({
  id: z.uuid(),
  name: z.string(),
  price_amount: z.int(),
  currency: z.literal("PEN"),
  max_points_of_sale: z.int().nullable(),
  active: z.boolean(),
  created_at: timestamp,
});
export const subscriptionSchema = z.object({
  status: z.enum(["trial", "active", "grace", "suspended"]),
  paid_through: timestamp,
  grace_ends_at: timestamp,
  plan: subscriptionPlanSchema.nullable(),
  has_payment_method: z.boolean(),
  next_charge_at: timestamp.nullable(),
  plans: z.array(subscriptionPlanSchema),
  invoices: z.array(
    z.object({
      id: z.uuid(),
      plan_name: z.string(),
      amount: z.int(),
      currency: z.literal("PEN"),
      status: z.enum(["open", "paid"]),
      attempts: z.int(),
      period_start: timestamp.nullable(),
      period_end: timestamp.nullable(),
      paid_at: timestamp.nullable(),
      created_at: timestamp,
    }),
  ),
});

export const cashCloseStatusSchema = z.object({
  status: z.enum(["pending", "ready"]),
  document_id: z.uuid().nullable(),
});

const totalsSchema = z.object({ sales_count: z.int(), passenger_count: z.int(), total_amount: z.int() });

export const dailySalesReportSchema = z.object({
  rows: z
    .array(
      totalsSchema.extend({
        point_of_sale_id: z.uuid(),
        route_id: z.uuid(),
        departure_id: z.uuid(),
        payment_method: z.enum(["cash", "yape_plin"]),
        route_origin: z.string(),
        route_destination: z.string(),
        departure_at: timestamp.nullable(),
      }),
    )
    .nullable()
    .transform((rows) => rows ?? []),
  totals: totalsSchema,
});

// A register as reports show it: X amounts are null while it is open (céntimos).
export const cashSessionSummarySchema = z.object({
  id: z.uuid(),
  point_of_sale_id: z.uuid(),
  business_day_id: z.uuid().nullable(),
  opened_by: z.uuid(),
  opened_at: timestamp,
  opening_amount: z.int(),
  status: z.enum(["open", "closed"]),
  closed_by: z.uuid().nullable(),
  closed_at: timestamp.nullable(),
  cash_sales_amount: z.int().nullable(),
  expected_amount: z.int().nullable(),
  declared_amount: z.int().nullable(),
  difference_amount: z.int().nullable(),
  sales_count: z.int(),
  passenger_count: z.int(),
  total_amount: z.int(),
  document_id: z.uuid().nullable(),
});

/** The worker's open register, or the last it opened; null before its first one. */
export const cashSessionReportSchema = dailySalesReportSchema.extend({
  cash_session: cashSessionSummarySchema.nullable(),
});

export const dayDetailSchema = z.object({
  day: businessDayTotalSchema,
  cash_sessions: z.array(cashSessionSummarySchema),
  z_document_id: z.uuid().nullable(),
  totals: totalsSchema,
});

export const errorBodySchema = z.object({
  error: z.string(),
  field: z.string().optional(),
});

export type Role = z.infer<typeof roleSchema>;
export type Principal = z.infer<typeof principalSchema>;
export type Organization = z.infer<typeof organizationSchema>;
export type PointOfSale = z.infer<typeof pointOfSaleSchema>;
export type User = z.infer<typeof userSchema>;
export type ManagedUser = z.infer<typeof managedUserSchema>;
export type Route = z.infer<typeof routeSchema>;
export type Departure = z.infer<typeof departureSchema>;
export type CashSession = z.infer<typeof cashSessionSchema>;
export type Sale = z.output<typeof saleSchema>;
export type BusinessDay = z.infer<typeof businessDaySchema>;
export type BusinessDayClose = z.infer<typeof businessDayCloseSchema>;
export type BusinessDaySummary = z.infer<typeof businessDaySummarySchema>;
export type BusinessDayTotal = z.infer<typeof businessDayTotalSchema>;
export type DailySalesRow = z.output<typeof dailySalesReportSchema>["rows"][number];
export type CashSessionSummary = z.infer<typeof cashSessionSummarySchema>;
export type Driver = z.infer<typeof driverSchema>;
export type SubscriptionPlan = z.infer<typeof subscriptionPlanSchema>;
