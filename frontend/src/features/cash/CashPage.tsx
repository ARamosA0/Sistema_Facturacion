import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { Link } from "react-router";
import { z } from "zod";
import { api, errorMessage } from "../../shared/api/client";
import type { CashSession } from "../../shared/api/schemas";
import { useOrganizationId } from "../../shared/auth/session";
import { formatDateTime, formatDifference, formatSoles, solesInput } from "../../shared/format";
import { TextField } from "../../shared/ui/fields";
import { BusinessDayCard } from "./BusinessDayCard";
import { useCurrentBusinessDay } from "./businessDay";
import { currentSessionKey, useCurrentCashSession } from "./currentSession";
import { OpenRegisterForm } from "./OpenRegisterForm";

const closeSchema = z.object({
  amount: solesInput("Ingresa un monto en soles, p. ej. 50.00"),
  password: z.string().min(1, { error: "Ingresa tu contraseña" }),
});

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
  const closeForm = useForm({ resolver: zodResolver(closeSchema), defaultValues: { amount: "", password: "" } });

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
        {current.data === null && day.data && <OpenRegisterForm onOpened={() => setClosed(null)} />}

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
            <p>
              <Link className="button" to="/sales">
                Ir a vender
              </Link>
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

        {/* The day after the register: its Z ends the day, once every register had its X. */}
        {current.isSuccess && day.isSuccess && <BusinessDayCard day={day.data} registerOpen={current.data !== null} />}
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
        {!!session.digital_sales_amount && (
          <p className="stub-row">
            <span>Yape/Plin (no es efectivo):</span> <span>{formatSoles(session.digital_sales_amount)}</span>
          </p>
        )}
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
