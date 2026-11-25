import { useQuery } from "@tanstack/react-query";
import { api, errorMessage } from "../../shared/api/client";
import { useOrganizationId } from "../../shared/auth/session";
import { formatDateTime, formatSoles } from "../../shared/format";
import { SalesTable } from "./SalesTable";

/** Worker: the sales of its open register or, without one, of the last it opened. Nothing else. */
export function MyCashSessionReport() {
  const orgId = useOrganizationId();
  const report = useQuery({
    queryKey: ["organizations", orgId, "reports", "my-cash-session"],
    queryFn: () => api.myCashSession(orgId),
  });
  const register = report.data?.cash_session;

  return (
    <section>
      <h1>Reporte diario</h1>
      {report.isPending && <p className="muted">Cargando…</p>}
      {report.isError && <p role="alert" className="form-error">{errorMessage(report.error)}</p>}
      {report.data && !register && <p className="muted">Todavía no abriste una caja.</p>}
      {register && (
        <>
          <dl className="details totals">
            <div className="lead">
              <dt>Total vendido</dt>
              <dd>{formatSoles(report.data!.totals.total_amount)}</dd>
            </div>
            <div className="lead">
              <dt>Ventas</dt>
              <dd>{`${report.data!.totals.sales_count} (${report.data!.totals.passenger_count} pasajeros)`}</dd>
            </div>
          </dl>
          <p>
            {register.status === "open"
              ? `Tu caja está abierta desde ${formatDateTime(register.opened_at)}`
              : `Tu última caja: abierta ${formatDateTime(register.opened_at)}, cerrada ${formatDateTime(register.closed_at!)}`}
          </p>
          <SalesTable rows={report.data!.rows} empty="No hay ventas en esta caja." />
        </>
      )}
    </section>
  );
}
