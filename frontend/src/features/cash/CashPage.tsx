import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { api, errorMessage } from "../../shared/api/client";
import type { CashSession } from "../../shared/api/schemas";
import { useOrganizationId } from "../../shared/auth/session";
import { formatDateTime, formatDifference, formatSoles, solesInput } from "../../shared/format";
import { TextField } from "../../shared/ui/fields";
import { BusinessDayCard } from "./BusinessDayCard";
import { currentDayKey, useCurrentBusinessDay } from "./businessDay";
import { currentSessionKey, useCurrentCashSession } from "./currentSession";

const amountSchema = z.object({ amount: solesInput("Ingresa un monto en soles, p. ej. 50.00") });
const closeSchema = amountSchema.extend({ password: z.string().min(1, { error: "Ingresa tu contraseña" }) });

/**
 * Worker register inside the point's business day: open it with the counted
 * cash, close it with the cash count (X close).
 */
export function CashPage() {
  const orgId = useOrganizationId();
  const client = useQueryClient();
  const current = useCurrentCashSession();
  const day = useCurrentBusinessDay();
  const [closed, setClosed] = useState<CashSession | null>(null);
  const openForm = useForm({ resolver: zodResolver(amountSchema), defaultValues: { amount: "" } });
  const closeForm = useForm({ resolver: zodResolver(closeSchema), defaultValues: { amount: "", password: "" } });

  const open = useMutation({
    mutationFn: (v: z.output<typeof amountSchema>) => api.openCashSession(orgId, v.amount),
    onSuccess: (session) => {
      setClosed(null);
      openForm.reset();
      client.setQueryData(currentSessionKey(orgId), session);
    },
    // business_day_not_open: another worker may have closed the day meanwhile.
    onError: () => client.invalidateQueries({ queryKey: currentDayKey(orgId) }),
  });
  const close = useMutation({
    mutationFn: ({ sessionId, amount, password }: { sessionId: string; amount: number; password: string }) =>
      api.closeCashSession(orgId, sessionId, amount, password),
    onSuccess: (session) => {
      setClosed(session);
      closeForm.reset();
      client.setQueryData(currentSessionKey(orgId), null);
    },
    onError: () => {
      closeForm.resetField("password");
      // cash_session_closed: an owner may have closed this register meanwhile.
      return client.invalidateQueries({ queryKey: currentSessionKey(orgId) });
    },
  });

  return (
    <section>
      <h1>Caja</h1>
      <div className="workspace">
        {current.isPending && <p className="muted">Cargando…</p>}
        {current.isError && <p role="alert" className="form-error">{errorMessage(current.error)}</p>}
        {closed && <CloseSummary session={closed} />}
        {day.isError && <p role="alert" className="form-error">{errorMessage(day.error)}</p>}
        {current.isSuccess && day.isSuccess && <BusinessDayCard day={day.data} registerOpen={current.data !== null} />}

        {current.data === null && day.data && (
          <form noValidate className="card" onSubmit={openForm.handleSubmit((v) => open.mutate(v))}>
            <h2>Abrir caja</h2>
            <TextField
              label="Monto inicial (S/)"
              inputMode="decimal"
              error={openForm.formState.errors.amount?.message}
              {...openForm.register("amount")}
            />
            {open.isError && <p role="alert" className="form-error">{errorMessage(open.error, { conflict: "Ya hay una caja abierta en tu punto de venta." })}</p>}
            <button type="submit" disabled={open.isPending}>
              Abrir caja
            </button>
          </form>
        )}

        {current.data && (
          <form
            noValidate
            className="card"
            onSubmit={closeForm.handleSubmit((v) => close.mutate({ sessionId: current.data!.id, ...v }))}
          >
            <h2>Caja abierta</h2>
            <p>
              Desde {formatDateTime(current.data.opened_at)} con {formatSoles(current.data.opening_amount)} iniciales.
            </p>
            <TextField
              label="Efectivo contado (S/)"
              inputMode="decimal"
              error={closeForm.formState.errors.amount?.message}
              {...closeForm.register("amount")}
            />
            <TextField
              label="Contraseña"
              type="password"
              autoComplete="current-password"
              error={closeForm.formState.errors.password?.message}
              {...closeForm.register("password")}
            />
            {close.isError && <p role="alert" className="form-error">{errorMessage(close.error)}</p>}
            <button type="submit" disabled={close.isPending}>
              Cerrar caja (cierre X)
            </button>
          </form>
        )}
      </div>
    </section>
  );
}

/** Totals of a closed session; the PDF link appears once the worker has generated it. */
function CloseSummary({ session }: { session: CashSession }) {
  const orgId = useOrganizationId();
  const status = useQuery({
    queryKey: ["organizations", orgId, "cash-sessions", session.id, "report"],
    queryFn: () => api.cashCloseStatus(orgId, session.id),
    refetchInterval: (q) => (q.state.data?.status === "ready" ? false : 2000),
  });

  return (
    <div className="stub" role="region" aria-label="Cierre de caja">
      <div className="stub-head">
        <span className="stub-mark">X</span>
        <h2>Caja cerrada</h2>
      </div>
      <div className="stub-body">
        <p className="stub-row">
          <span>Efectivo esperado:</span> <span>{formatSoles(session.expected_amount ?? 0)}</span>
        </p>
        <p className="stub-row">
          <span>Efectivo declarado:</span> <span>{formatSoles(session.declared_amount ?? 0)}</span>
        </p>
        <p className="stub-row">
          <span>Diferencia:</span>{" "}
          <strong className={(session.difference_amount ?? 0) < 0 ? "short" : undefined}>
            {formatDifference(session.difference_amount ?? 0)}
          </strong>
        </p>
        {status.data?.status === "ready" && status.data.document_id ? (
          <a href={api.documentDownloadUrl(orgId, status.data.document_id)}>Descargar cierre (PDF)</a>
        ) : (
          <p className="muted">Generando el documento de cierre…</p>
        )}
      </div>
    </div>
  );
}
