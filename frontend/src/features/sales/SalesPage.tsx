import { useQuery } from "@tanstack/react-query";
import { api, errorMessage } from "../../shared/api/client";
import { useOrganizationId, usePrincipal } from "../../shared/auth/session";

/** Worker landing. Cash sessions and ticket sales arrive in wave 1. */
export function SalesPage() {
  const orgId = useOrganizationId();
  const posId = usePrincipal().point_of_sale_id ?? "";
  const pos = useQuery({
    queryKey: ["organizations", orgId, "points-of-sale", posId],
    queryFn: () => api.getPointOfSale(orgId, posId),
    enabled: posId !== "",
  });

  return (
    <section>
      <h1>Ventas</h1>
      {pos.isError && <p role="alert" className="form-error">{errorMessage(pos.error)}</p>}
      {pos.data && (
        <p>
          Punto de venta: <strong>{pos.data.name}</strong>
        </p>
      )}
      <p className="muted">La apertura de caja y la venta de pasajes estarán disponibles próximamente.</p>
    </section>
  );
}
