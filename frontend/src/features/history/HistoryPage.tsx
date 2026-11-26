import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { api, errorMessage } from "../../shared/api/client";
import { useOrganizationId } from "../../shared/auth/session";
import { formatSoles, formatTime } from "../../shared/format";
import { TextField } from "../../shared/ui/fields";

const peruToday = () => new Date().toLocaleDateString("en-CA", { timeZone: "America/Lima" }); // YYYY-MM-DD

const documentState = {
  pending_issue: { label: "Pendiente", className: "badge muted" },
  retry_scheduled: { label: "Reintentando", className: "badge muted" },
  accepted: { label: "Aceptado", className: "badge" },
  rejected: { label: "Rechazado", className: "badge short" },
};

/** Owner: one day's fiscal documents and Yape/Plin charges, and which of them need attention. */
export function HistoryPage() {
  const orgId = useOrganizationId();
  const [date, setDate] = useState(peruToday);
  const points = useQuery({ queryKey: ["organizations", orgId, "points-of-sale"], queryFn: () => api.listPointsOfSale(orgId) });
  const documents = useQuery({
    queryKey: ["organizations", orgId, "fiscal-documents", date],
    queryFn: () => api.listFiscalDocuments(orgId, date),
    enabled: !!date,
  });
  const orders = useQuery({
    queryKey: ["organizations", orgId, "passenger-payment-orders", date],
    queryFn: () => api.listPaymentOrders(orgId, date),
    enabled: !!date,
  });
  const pointName = new Map(points.data?.map((p) => [p.id, p.name]));

  return (
    <section>
      <div className="page-head">
        <h1>Cobros y comprobantes</h1>
        <div className="end">
          <TextField label="Día" type="date" value={date} onChange={(e) => setDate(e.target.value)} />
        </div>
      </div>

      <h2>Comprobantes</h2>
      {documents.isError && <p role="alert" className="form-error">{errorMessage(documents.error)}</p>}
      {documents.data?.length === 0 && <p className="muted">No hay comprobantes este día.</p>}
      {!!documents.data?.length && (
        <div className="table-scroll">
          <table className="cards">
            <thead>
              <tr>
                <th scope="col">Comprobante</th>
                <th scope="col">Hora</th>
                <th scope="col">Cliente</th>
                <th scope="col">Punto de venta</th>
                <th scope="col" className="num">Total</th>
                <th scope="col">Estado</th>
              </tr>
            </thead>
            <tbody>
              {documents.data.map((d) => {
                const state = documentState[d.status];
                return (
                  <tr key={d.id}>
                    <td>
                      {d.kind === "boleta" ? "Boleta" : "Factura"} {d.series}-{String(d.number).padStart(8, "0")}
                    </td>
                    <td data-label="Hora">{formatTime(d.issued_at)}</td>
                    <td data-label="Cliente">
                      {d.customer_document}
                      {d.customer_name && ` · ${d.customer_name}`}
                    </td>
                    <td data-label="Punto de venta">{pointName.get(d.point_of_sale_id) ?? "—"}</td>
                    <td className="num" data-label="Total">
                      {formatSoles(d.total_amount)}
                    </td>
                    <td data-label="Estado">
                      <span className={state.className}>{state.label}</span>
                      {d.rejection_reason && ` ${d.rejection_reason}`}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}

      <h2>Cobros Yape/Plin</h2>
      {orders.isError && <p role="alert" className="form-error">{errorMessage(orders.error)}</p>}
      {orders.data?.length === 0 && <p className="muted">No hay cobros Yape/Plin este día.</p>}
      {!!orders.data?.length && (
        <div className="table-scroll">
          <table className="cards">
            <thead>
              <tr>
                <th scope="col">Operación</th>
                <th scope="col">Hora</th>
                <th scope="col">Punto de venta</th>
                <th scope="col" className="num">Monto</th>
                <th scope="col">Estado</th>
              </tr>
            </thead>
            <tbody>
              {orders.data.map((o) => (
                <tr key={o.id}>
                  <td>
                    {o.provider} {o.provider_reference}
                  </td>
                  <td data-label="Hora">{formatTime(o.created_at)}</td>
                  <td data-label="Punto de venta">{pointName.get(o.point_of_sale_id) ?? "—"}</td>
                  <td className="num" data-label="Monto">
                    {formatSoles(o.amount)}
                  </td>
                  <td data-label="Estado">
                    {o.status === "paid" && <span className="badge">Pagado</span>}
                    {o.status === "paid_after_expiry" && <span className="badge short">Pagado fuera de plazo: devolver</span>}
                    {/* An unpaid order stays pending; past its window its sale has expired. */}
                    {o.status === "pending" &&
                      (new Date(o.expires_at) < new Date() ? (
                        <span className="badge muted">Venció sin pago</span>
                      ) : (
                        <span className="badge muted">Esperando pago</span>
                      ))}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}
