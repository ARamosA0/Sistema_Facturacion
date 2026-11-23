import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router";
import { api, errorMessage } from "../../shared/api/client";
import { useOrganizationId, usePrincipal } from "../../shared/auth/session";

/** Worker landing: its point of sale and the way to the register and to selling. */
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
      <p>
        Abre tu <Link to="/cash">caja</Link> y luego <Link to="/sales/new">vende pasajes</Link>.
      </p>
    </section>
  );
}
