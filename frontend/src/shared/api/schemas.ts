import { z } from "zod";

// Runtime contract of api/openapi/v1.yaml. Every response is validated here.
export const roleSchema = z.enum(["admin", "owner", "worker"]);

export const principalSchema = z.object({
  user_id: z.uuid(),
  role: roleSchema,
  organization_id: z.uuid().nullable(),
  point_of_sale_id: z.uuid().nullable(),
});

export const organizationSchema = z.object({
  id: z.uuid(),
  legal_name: z.string(),
  tax_id: z.string().nullable(),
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
  payment_method: z.enum(["cash"]),
  status: z.enum(["confirmed"]),
  created_at: timestamp,
});

export const cashCloseStatusSchema = z.object({
  status: z.enum(["pending", "ready"]),
  document_id: z.uuid().nullable(),
});

const totalsSchema = z.object({ sales_count: z.int(), passenger_count: z.int(), total_amount: z.int() });

export const dailySalesReportSchema = z.object({
  date: z.iso.date(),
  rows: z
    .array(
      totalsSchema.extend({
        point_of_sale_id: z.uuid(),
        route_id: z.uuid(),
        departure_id: z.uuid(),
        payment_method: z.enum(["cash"]),
        route_origin: z.string(),
        route_destination: z.string(),
        departure_at: timestamp.nullable(),
      }),
    )
    .nullable()
    .transform((rows) => rows ?? []),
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
export type Route = z.infer<typeof routeSchema>;
export type Departure = z.infer<typeof departureSchema>;
export type CashSession = z.infer<typeof cashSessionSchema>;
export type DailySalesRow = z.output<typeof dailySalesReportSchema>["rows"][number];
