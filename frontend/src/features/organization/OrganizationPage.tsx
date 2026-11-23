import { useQuery } from "@tanstack/react-query";
import { api, errorMessage } from "../../shared/api/client";
import { useOrganizationId } from "../../shared/auth/session";

export function OrganizationPage() {
  const orgId = useOrganizationId();
  const org = useQuery({ queryKey: ["organizations", orgId], queryFn: () => api.getOrganization(orgId) });

  return (
    <section>
      <h1>Organización</h1>
      {org.isPending && <p className="muted">Cargando…</p>}
      {org.isError && <p role="alert" className="form-error">{errorMessage(org.error)}</p>}
      {org.data && (
        <dl className="details">
          <dt>Razón social</dt>
          <dd>{org.data.legal_name}</dd>
          <dt>RUC</dt>
          <dd>{org.data.tax_id ?? "Sin registrar"}</dd>
        </dl>
      )}
    </section>
  );
}
