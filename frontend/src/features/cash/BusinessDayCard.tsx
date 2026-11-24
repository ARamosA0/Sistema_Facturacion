import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { api, errorMessage } from "../../shared/api/client";
import type { BusinessDay, BusinessDayClose } from "../../shared/api/schemas";
import { useOrganizationId } from "../../shared/auth/session";
import { formatDateTime, formatDifference, formatSoles } from "../../shared/format";
import { TextField } from "../../shared/ui/fields";
import { currentDayKey } from "./businessDay";

const zSchema = z.object({ password: z.string().min(1, { error: "Ingresa tu contraseña" }) });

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
  const zForm = useForm({ resolver: zodResolver(zSchema), defaultValues: { password: "" } });
  const close = useMutation({
    mutationFn: ({ dayId, password }: { dayId: string; password: string }) => api.closeBusinessDay(orgId, dayId, password),
    onSuccess: (z) => {
      setClosed(z);
      zForm.reset();
      client.setQueryData(currentDayKey(orgId), null);
    },
    onError: () => {
      zForm.resetField("password");
      return refreshDay();
    },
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
        <form
          noValidate
          className="card"
          onSubmit={zForm.handleSubmit((v) => close.mutate({ dayId: day.id, password: v.password }))}
        >
          <h2>Día operativo</h2>
          <p>Abierto desde {formatDateTime(day.opened_at)}</p>
          {registerOpen ? (
            <p className="muted">Cierra la caja con el cierre X antes del cierre Z.</p>
          ) : (
            // Only one password field on the page: the X form has its own while a register is open.
            <TextField
              label="Contraseña"
              type="password"
              autoComplete="current-password"
              error={zForm.formState.errors.password?.message}
              {...zForm.register("password")}
            />
          )}
          {close.isError && <p role="alert" className="form-error">{errorMessage(close.error)}</p>}
          <button type="submit" disabled={registerOpen || close.isPending}>
            Cierre Z
          </button>
        </form>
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
    <div className="stub" role="region" aria-label="Cierre Z">
      <div className="stub-head">
        <span className="stub-mark">Z</span>
        <h2>Día cerrado</h2>
      </div>
      <div className="stub-body">
        <p className="stub-row">
          <span>Turnos:</span> <span>{close.shifts.length}</span>
        </p>
        <p className="stub-row">
          <span>Ventas:</span>{" "}
          <span>
            {close.sales_count} ({close.passenger_count} pasajeros)
          </span>
        </p>
        <p className="stub-row">
          <span>Efectivo esperado:</span> <span>{formatSoles(close.expected_amount)}</span>
        </p>
        <p className="stub-row">
          <span>Efectivo declarado:</span> <span>{formatSoles(close.declared_amount)}</span>
        </p>
        <p className="stub-row">
          <span>Diferencia:</span>{" "}
          <strong className={close.difference_amount < 0 ? "short" : undefined}>{formatDifference(close.difference_amount)}</strong>
        </p>
        {status.data?.status === "ready" && status.data.document_id ? (
          <a href={api.documentDownloadUrl(orgId, status.data.document_id)}>Descargar reporte Z (PDF)</a>
        ) : (
          <p className="muted">Generando el reporte Z…</p>
        )}
      </div>
    </div>
  );
}
