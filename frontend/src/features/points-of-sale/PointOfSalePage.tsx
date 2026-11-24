import { useQuery } from "@tanstack/react-query";
import { Link, useParams } from "react-router";
import { api, errorMessage } from "../../shared/api/client";
import { useOrganizationId } from "../../shared/auth/session";
import { displayName, statusLabel } from "../workers/ProfileFields";

/** Owner: one point of sale and the workers assigned to it. */
export function PointOfSalePage() {
  const orgId = useOrganizationId();
  const { posId = "" } = useParams();
  const point = useQuery({
    queryKey: ["organizations", orgId, "points-of-sale", posId],
    queryFn: () => api.getPointOfSale(orgId, posId),
  });
  const users = useQuery({
    queryKey: ["organizations", orgId, "users", { pointOfSaleId: posId }],
    queryFn: () => api.listUsers(orgId, posId),
  });

  return (
    <section>
      <h1>{point.data?.name ?? "Punto de venta"}</h1>
      <p>
        <Link to="/points-of-sale">Volver a puntos de venta</Link>
      </p>
      {(point.isPending || users.isPending) && <p className="muted">Cargando…</p>}
      {point.isError && <p role="alert" className="form-error">{errorMessage(point.error)}</p>}
      {users.isError && <p role="alert" className="form-error">{errorMessage(users.error)}</p>}
      <h2>Trabajadores</h2>
      {users.data?.length === 0 && <p className="muted">Este punto de venta aún no tiene trabajadores.</p>}
      {!!users.data?.length && (
        <div className="table-scroll">
        <table>
          <thead>
            <tr>
              <th scope="col">Nombre</th>
              <th scope="col">DNI</th>
              <th scope="col">Correo</th>
              <th scope="col">Estado</th>
            </tr>
          </thead>
          <tbody>
            {users.data.map((u) => (
              <tr key={u.id}>
                <td>
                  <Link to={`/workers/${u.id}`}>{displayName(u)}</Link>
                </td>
                <td>{u.dni ?? "—"}</td>
                <td>{u.email}</td>
                <td>{statusLabel(u.status)}</td>
              </tr>
            ))}
          </tbody>
        </table>
        </div>
      )}
    </section>
  );
}
