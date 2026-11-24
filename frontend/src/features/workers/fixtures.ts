import { ORG_ID, POS_A } from "../../test/fixtures";

/** A worker as GET /users returns it. */
export const worker = {
  id: "01a20917-b000-7000-8000-0000000000aa",
  organization_id: ORG_ID,
  email: "ana@demo.test",
  role: "worker",
  point_of_sale_id: POS_A,
  first_name: "Ana",
  last_name: "Quispe",
  dni: "12345678",
  phone: "987654321",
  status: "active",
  created_at: "2026-11-01T15:00:00Z",
  deactivated_at: null,
};
