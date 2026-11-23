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
