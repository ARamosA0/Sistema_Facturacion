import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { Link, useParams } from "react-router";
import { z } from "zod";
import { api, errorMessage } from "../../shared/api/client";
import type { CashSessionSummary } from "../../shared/api/schemas";
import { useOrganizationId, usePrincipal, useReportsPath } from "../../shared/auth/session";
import { formatDate, formatDateTime, formatDifference, formatSoles, solesInput } from "../../shared/format";
import { TextField } from "../../shared/ui/fields";
import { Panel } from "../../shared/ui/Panel";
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
  const point = d && (points.data?.find((p) => p.id === d.day.point_of_sale_id)?.name ?? d.day.point_of_sale_id);

  return (
    <section className="split">
      <div>
        <p className="crumb">
          <Link to={`${reports}/days`}>Días operativos</Link>
        </p>
        <div className="page-head">
          <h1>{d ? `${point} · ${formatDate(d.day.opened_at)}` : "Día operativo"}</h1>
          {d && <span className="badge">{d.day.status === "open" ? "Abierto" : "Cerrado"}</span>}
          {d && (
            <p className="end actions">
              <Link className="button" to={`${reports}/daily?day=${d.day.id}`}>
                Ventas del día por ruta y salida
              </Link>
              {d.z_document_id && (
                <a className="button" href={api.documentDownloadUrl(orgId, d.z_document_id)}>
                  PDF del Z
                </a>
              )}
            </p>
          )}
        </div>
        {detail.isPending && <p className="muted">Cargando…</p>}
        {detail.isError && <p role="alert" className="form-error">{errorMessage(detail.error)}</p>}
        {d && (
          <>
            <dl className="details totals">
              <div>
                <dt>Apertura</dt>
                <dd>{formatDateTime(d.day.opened_at)}</dd>
              </div>
              <div>
                <dt>Cierre Z</dt>
                <dd>{d.day.closed_at ? formatDateTime(d.day.closed_at) : "Abierto"}</dd>
              </div>
              <div className="lead">
                <dt>Total vendido</dt>
                <dd>{formatSoles(d.totals.total_amount)}</dd>
              </div>
              <div className="lead">
                <dt>Ventas</dt>
                <dd>
                  {d.totals.sales_count} ({d.totals.passenger_count} pasajeros)
                </dd>
              </div>
            </dl>
            {closedName && (
              <p role="status" className="form-success">
                Caja de {closedName} cerrada. Sus montos aparecen aquí en unos segundos.
              </p>
            )}
            <h2>Cajas</h2>
            {d.cash_sessions.length === 0 && <p className="muted">Aún no se abrió ninguna caja este día.</p>}
            {d.cash_sessions.length > 0 && (
              <div className="table-scroll">
                <table className="cards">
                  <thead>
                    <tr>
                      <th scope="col">Turno</th>
                      <th scope="col">Cajero</th>
                      <th scope="col">Apertura</th>
                      <th scope="col">Cierre</th>
                      <th scope="col">Estado</th>
                      <th scope="col" className="num">Ventas</th>
                      <th scope="col" className="num">Total</th>
                      <th scope="col" className="num">Esperado</th>
                      <th scope="col" className="num">Declarado</th>
                      <th scope="col" className="num">Diferencia</th>
                      <th scope="col">Cierre X</th>
                    </tr>
                  </thead>
                  <tbody>
                    {d.cash_sessions.map((r, i) => (
                      <tr key={r.id}>
                        <td className="turn">{i + 1}</td>
                        <td className="who">{cashier(r)}</td>
                        <td data-label="Apertura">{formatDateTime(r.opened_at)}</td>
                        <td data-label="Cierre">{r.closed_at ? formatDateTime(r.closed_at) : "—"}</td>
                        <td data-label="Estado">{state(r)}</td>
                        <td className="num" data-label="Ventas">
                          {r.sales_count}
                        </td>
                        <td className="num" data-label="Total">
                          {formatSoles(r.total_amount)}
                        </td>
                        <td className="num" data-label="Esperado">
                          {money(r.expected_amount)}
                        </td>
                        <td className="num" data-label="Declarado">
                          {money(r.declared_amount)}
                        </td>
                        <td className={(r.difference_amount ?? 0) < 0 ? "num short" : "num"} data-label="Diferencia">
                          {r.difference_amount === null ? "—" : formatDifference(r.difference_amount)}
                        </td>
                        <td>
                          {r.document_id && <a href={api.documentDownloadUrl(orgId, r.document_id)}>PDF del X</a>}
                          {canClose && r.status === "open" && (
                            <button type="button" aria-expanded={closing?.id === r.id} onClick={() => setClosing(r)}>
                              Cerrar caja
                            </button>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </>
        )}
      </div>

      {closing && (
        <Panel key={closing.id} label={`Cerrar la caja de ${cashier(closing)}`} onClose={() => setClosing(null)}>
          <CloseRegisterForm
            register={closing}
            cashier={cashier(closing)}
            onClosed={() => {
              setClosedName(cashier(closing));
              setClosing(null);
              return client.invalidateQueries({ queryKey: key });
            }}
          />
        </Panel>
      )}
    </section>
  );
}

const closeSchema = z.object({
  amount: solesInput("Ingresa el efectivo contado en soles, p. ej. 90.00"),
  password: z.string().min(1, { error: "Ingresa tu contraseña" }),
});

/** The X close of a register left open, with the cash counted and the owner's password. */
function CloseRegisterForm(props: { register: CashSessionSummary; cashier: string; onClosed: () => void }) {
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
      </button>
    </form>
  );
}
