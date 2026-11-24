import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { Link, useParams } from "react-router";
import { z } from "zod";
import { api, errorMessage } from "../../shared/api/client";
import type { CashSessionSummary } from "../../shared/api/schemas";
import { useOrganizationId, usePrincipal, useReportsPath } from "../../shared/auth/session";
import { formatDateTime, formatDifference, formatSoles, solesInput } from "../../shared/format";
import { TextField } from "../../shared/ui/fields";
import { displayName } from "../workers/ProfileFields";

const money = (cents: number | null) => (cents === null ? "—" : formatSoles(cents));
const state = (r: CashSessionSummary) =>
  r.status === "open" ? "En curso" : r.closed_by && r.closed_by !== r.opened_by ? "Cerrada por el propietario" : "Cerrada";

/**
 * Owner: one business day with every register, open or closed, its X and Z
 * PDFs, and the closing of a register its worker left open.
 */
export function BusinessDayPage() {
  const orgId = useOrganizationId();
  const { dayId = "" } = useParams();
  const client = useQueryClient();
  const key = ["organizations", orgId, "reports", "business-days", dayId, "detail"];
  const detail = useQuery({
    queryKey: key,
    queryFn: () => api.dayDetail(orgId, dayId),
    // An open day changes as registers open, sell and close.
    refetchInterval: (q) => (q.state.data?.day.status === "open" ? 5000 : false),
  });
  const users = useQuery({ queryKey: ["organizations", orgId, "users", {}], queryFn: () => api.listUsers(orgId) });
  const points = useQuery({ queryKey: ["organizations", orgId, "points-of-sale"], queryFn: () => api.listPointsOfSale(orgId) });
  const [closing, setClosing] = useState<CashSessionSummary | null>(null);
  const reports = useReportsPath();
  const canClose = usePrincipal().role === "owner"; // the admin only reads
  const [closedName, setClosedName] = useState("");

  const userName = new Map(users.data?.map((u) => [u.id, displayName(u)]));
  const cashier = (r: CashSessionSummary) => userName.get(r.opened_by) ?? r.opened_by;
  const d = detail.data;

  return (
    <section>
      <h1>Día operativo</h1>
      <p>
        <Link to={`${reports}/days`}>Volver a días operativos</Link>
      </p>
      {detail.isPending && <p className="muted">Cargando…</p>}
      {detail.isError && <p role="alert" className="form-error">{errorMessage(detail.error)}</p>}
      {d && (
        <>
          <dl className="details">
            <dt>Punto de venta</dt>
            <dd>{points.data?.find((p) => p.id === d.day.point_of_sale_id)?.name ?? d.day.point_of_sale_id}</dd>
            <dt>Apertura</dt>
            <dd>{formatDateTime(d.day.opened_at)}</dd>
            <dt>Cierre Z</dt>
            <dd>{d.day.closed_at ? formatDateTime(d.day.closed_at) : "Abierto"}</dd>
            <dt>Total vendido</dt>
            <dd>{formatSoles(d.totals.total_amount)}</dd>
          </dl>
          <p>
            <Link to={`${reports}/daily?day=${d.day.id}`}>Ventas del día por ruta y salida</Link>
            {d.z_document_id && (
              <>
                {" · "}
                <a href={api.documentDownloadUrl(orgId, d.z_document_id)}>PDF del Z</a>
              </>
            )}
          </p>
          {closedName && (
            <p role="status" className="form-success">
              Caja de {closedName} cerrada. Sus montos aparecen aquí en unos segundos.
            </p>
          )}
          <h2>Cajas</h2>
          {d.cash_sessions.length === 0 && <p className="muted">Aún no se abrió ninguna caja este día.</p>}
          {d.cash_sessions.length > 0 && (
            <table>
              <thead>
                <tr>
                  <th scope="col">Cajero</th>
                  <th scope="col">Apertura</th>
                  <th scope="col">Cierre</th>
                  <th scope="col">Estado</th>
                  <th scope="col">Ventas</th>
                  <th scope="col">Total</th>
                  <th scope="col">Esperado</th>
                  <th scope="col">Declarado</th>
                  <th scope="col">Diferencia</th>
                  <th scope="col">Cierre X</th>
                </tr>
              </thead>
              <tbody>
                {d.cash_sessions.map((r) => (
                  <tr key={r.id}>
                    <td>{cashier(r)}</td>
                    <td>{formatDateTime(r.opened_at)}</td>
                    <td>{r.closed_at ? formatDateTime(r.closed_at) : "—"}</td>
                    <td>{state(r)}</td>
                    <td>{r.sales_count}</td>
                    <td>{formatSoles(r.total_amount)}</td>
                    <td>{money(r.expected_amount)}</td>
                    <td>{money(r.declared_amount)}</td>
                    <td>{r.difference_amount === null ? "—" : formatDifference(r.difference_amount)}</td>
                    <td>
                      {r.document_id && <a href={api.documentDownloadUrl(orgId, r.document_id)}>PDF del X</a>}
                      {canClose && r.status === "open" && (
                        <button type="button" className="secondary" onClick={() => setClosing(r)}>
                          Cerrar caja
                        </button>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
          {closing && (
            <CloseRegisterForm
              key={closing.id}
              register={closing}
              cashier={cashier(closing)}
              onClosed={() => {
                setClosedName(cashier(closing));
                setClosing(null);
                return client.invalidateQueries({ queryKey: key });
              }}
              onCancel={() => setClosing(null)}
            />
          )}
        </>
      )}
    </section>
  );
}

const closeSchema = z.object({
  amount: solesInput("Ingresa el efectivo contado en soles, p. ej. 90.00"),
  password: z.string().min(1, { error: "Ingresa tu contraseña" }),
});

/** The X close of a register left open, with the cash counted and the owner's password. */
function CloseRegisterForm(props: { register: CashSessionSummary; cashier: string; onClosed: () => void; onCancel: () => void }) {
  const orgId = useOrganizationId();
  const form = useForm({ resolver: zodResolver(closeSchema), defaultValues: { amount: "", password: "" } });
  const close = useMutation({
    mutationFn: (v: z.output<typeof closeSchema>) => api.closeCashSession(orgId, props.register.id, v.amount, v.password),
    onSuccess: props.onClosed,
    onError: () => form.resetField("password"),
  });

  return (
    <form
      noValidate
      className="card"
      aria-label={`Cerrar la caja de ${props.cashier}`}
      onSubmit={form.handleSubmit((v) => close.mutate(v))}
    >
      <h2>Cerrar la caja de {props.cashier}</h2>
      <p className="muted">El cierre X queda a tu nombre; el PDF lo indica.</p>
      <TextField label="Efectivo contado (S/)" inputMode="decimal" error={form.formState.errors.amount?.message} {...form.register("amount")} />
      <TextField
        label="Contraseña"
        type="password"
        autoComplete="current-password"
        error={form.formState.errors.password?.message}
        {...form.register("password")}
      />
      {close.isError && <p role="alert" className="form-error">{errorMessage(close.error)}</p>}
      <button type="submit" disabled={close.isPending}>
        Cerrar caja
      </button>{" "}
      <button type="button" className="secondary" onClick={props.onCancel}>
        Cancelar
      </button>
    </form>
  );
}
