import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { api, errorMessage } from "../../shared/api/client";
import type { BusinessDay, BusinessDayClose } from "../../shared/api/schemas";
import { useOrganizationId } from "../../shared/auth/session";
import { formatDateTime, formatDifference, formatSoles } from "../../shared/format";
import { currentDayKey } from "./businessDay";

/**
 * The point's operational day: opened by hand, closed with the Z once every
 * register of the day had its X close. There is no cut-off time.
 */
export function BusinessDayCard({ day, registerOpen }: { day: BusinessDay | null; registerOpen: boolean }) {
  const orgId = useOrganizationId();
  const client = useQueryClient();
  const [closed, setClosed] = useState<BusinessDayClose | null>(null);
  // Any worker of the point opens or closes the day: on a conflict this page is stale.
  const refreshDay = () => client.invalidateQueries({ queryKey: currentDayKey(orgId) });

  const open = useMutation({
    mutationFn: () => api.openBusinessDay(orgId),
    onSuccess: (opened) => {
      setClosed(null);
      client.setQueryData(currentDayKey(orgId), opened);
    },
    onError: refreshDay,
  });
  const close = useMutation({
    mutationFn: (dayId: string) => api.closeBusinessDay(orgId, dayId),
    onSuccess: (z) => {
      setClosed(z);
      client.setQueryData(currentDayKey(orgId), null);
    },
    onError: refreshDay,
  });

  return (
    <>
      {closed && <ZCloseSummary close={closed} />}
      {day === null && (
        <div className="card">
          <h2>Día operativo</h2>
          <p>No hay un día operativo abierto en tu punto de venta.</p>
          {open.isError && <p role="alert" className="form-error">{errorMessage(open.error)}</p>}
          <button type="button" disabled={open.isPending} onClick={() => open.mutate()}>
            Abrir día
          </button>
        </div>
      )}
      {day && (
        <div className="card">
          <h2>Día operativo</h2>
          <p>Abierto desde {formatDateTime(day.opened_at)}.</p>
          {registerOpen && <p className="muted">Cierra la caja con el cierre X antes del cierre Z.</p>}
          {close.isError && <p role="alert" className="form-error">{errorMessage(close.error)}</p>}
          <button type="button" disabled={registerOpen || close.isPending} onClick={() => close.mutate(day.id)}>
            Cierre Z
          </button>
        </div>
      )}
    </>
  );
}

/** The day's totals; the Z PDF link appears once the worker has generated it. */
function ZCloseSummary({ close }: { close: BusinessDayClose }) {
  const orgId = useOrganizationId();
  const status = useQuery({
    queryKey: ["organizations", orgId, "business-days", close.business_day_id, "report"],
    queryFn: () => api.businessDayReportStatus(orgId, close.business_day_id),
    refetchInterval: (q) => (q.state.data?.status === "ready" ? false : 2000),
  });

  return (
    <div className="card" role="region" aria-label="Cierre Z">
      <h2>Día cerrado</h2>
      <p>Turnos: {close.shifts.length}</p>
      <p>
        Ventas: {close.sales_count} ({close.passenger_count} pasajeros)
      </p>
      <p>Efectivo esperado: {formatSoles(close.expected_amount)}</p>
      <p>Efectivo declarado: {formatSoles(close.declared_amount)}</p>
      <p>
        Diferencia: <strong>{formatDifference(close.difference_amount)}</strong>
      </p>
      {status.data?.status === "ready" && status.data.document_id ? (
        <a href={api.documentDownloadUrl(orgId, status.data.document_id)}>Descargar reporte Z (PDF)</a>
      ) : (
        <p className="muted">Generando el reporte Z…</p>
      )}
    </div>
  );
}
