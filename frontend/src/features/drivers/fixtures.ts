import { ORG_ID } from "../../test/fixtures";

/** A driver as GET /drivers returns it. */
export const driver = (id: string, first: string, dni: string, overrides: object = {}) => ({
  id,
  organization_id: ORG_ID,
  first_name: first,
  last_name: "Pérez",
  dni,
  license_number: "Q12345678",
  license_category: "A-IIIb",
  license_expires_on: "2030-12-31",
  phone: "987654321",
  active: true,
  ...overrides,
});

export const juan = driver("01a20f00-0000-7000-8000-0000000000d1", "Juan", "11111111");
export const luis = driver("01a20f00-0000-7000-8000-0000000000d2", "Luis", "22222222");
export const raul = driver("01a20f00-0000-7000-8000-0000000000d3", "Raúl", "33333333", { license_expires_on: "2026-01-01" });
