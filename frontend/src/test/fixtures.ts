export const ORG_ID = "01a20917-aefb-76f1-8c37-152c6cbe4cc4";
export const ORG2_ID = "01a20917-aefb-76f1-8c37-152c6cbe4cc5";
export const POS_A = "01a20917-af74-7c3a-924c-03b2a856d0e5";
export const POS_B = "01a20917-af74-7c3a-924c-03b2a856d0e6";

export const adminPrincipal = {
  user_id: "01a20917-b000-7000-8000-000000000003",
  role: "admin",
  organization_id: null,
  point_of_sale_id: null,
};
export const ownerPrincipal = {
  user_id: "01a20917-b000-7000-8000-000000000001",
  role: "owner",
  organization_id: ORG_ID,
  point_of_sale_id: null,
};
export const workerPrincipal = {
  user_id: "01a20917-b000-7000-8000-000000000002",
  role: "worker",
  organization_id: ORG_ID,
  point_of_sale_id: POS_A,
};

export const organization = { id: ORG_ID, legal_name: "Transportes Demo SAC", tax_id: "20123456789" };
export const organization2 = { id: ORG2_ID, legal_name: "Expreso Sur EIRL", tax_id: null };
export const posA = { id: POS_A, organization_id: ORG_ID, name: "Agencia Lima" };
export const posB = { id: POS_B, organization_id: ORG_ID, name: "Agencia Norte" };
