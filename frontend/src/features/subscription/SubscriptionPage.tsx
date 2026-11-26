import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { api, errorMessage } from "../../shared/api/client";
import type { SubscriptionPlan } from "../../shared/api/schemas";
import { useOrganizationId } from "../../shared/auth/session";
import { formatDate, formatSoles } from "../../shared/format";

const states = { trial: "En prueba", active: "Activa", grace: "En gracia", suspended: "Suspendida" };

const limit = (p: SubscriptionPlan) =>
  p.max_points_of_sale === null ? "puntos de venta sin límite" : `hasta ${p.max_points_of_sale} puntos de venta`;

/** Owner: the organization's subscription, its plan, the payment method renewals are charged to and the invoices. */
export function SubscriptionPage() {
  const orgId = useOrganizationId();
  const client = useQueryClient();
  const queryKey = ["organizations", orgId, "subscription"]; // shared with the layout's notice
  const sub = useQuery({ queryKey, queryFn: () => api.subscription(orgId) });
  const [picked, setPicked] = useState<string | null>(null);
  const choose = useMutation({
    mutationFn: (planId: string) => api.choosePlan(orgId, planId),
    onSuccess: (s) => client.setQueryData(queryKey, s),
  });
  const checkout = useMutation({ mutationFn: () => api.startSubscriptionCheckout(orgId) });
  const s = sub.data;
  const chosen = picked ?? s?.plan?.id ?? "";

  return (
    <section>
      <div className="page-head">
        <h1>Suscripción</h1>
        {s && <span className="badge">{states[s.status]}</span>}
        {s && (
          <p className="muted">
            {s.status === "trial" && `Prueba gratis hasta el ${formatDate(s.paid_through)}.`}
            {s.status === "active" && `Pagada hasta el ${formatDate(s.paid_through)}.`}
            {s.status === "grace" && `La renovación se rechazó: todo funciona hasta el ${formatDate(s.grace_ends_at)}.`}
            {s.status === "suspended" && "Solo se puede consultar, cerrar lo abierto y pagar."}
          </p>
        )}
      </div>
      {sub.isPending && <p className="muted">Cargando…</p>}
      {sub.isError && <p role="alert" className="form-error">{errorMessage(sub.error)}</p>}

      {s && (
        <>
          <h2>Plan</h2>
          {s.plan ? (
            <p>
              Tu plan: {s.plan.name} · {formatSoles(s.plan.price_amount)} al mes · {limit(s.plan)}
              {s.next_charge_at && `. Próximo cobro: ${formatDate(s.next_charge_at)}`}
            </p>
          ) : (
            <p className="muted">Aún no eliges un plan.</p>
          )}
          {s.plans.length === 0 && !s.plan && <p className="muted">La plataforma aún no ofrece planes.</p>}
          {s.plans.length > 0 && (
            <form
              noValidate
              onSubmit={(e) => {
                e.preventDefault();
                choose.mutate(chosen);
              }}
            >
              <fieldset className="choice">
                <legend>Planes</legend>
                {s.plans.map((p) => (
                  <label key={p.id}>
                    <input type="radio" name="plan" value={p.id} checked={chosen === p.id} onChange={() => setPicked(p.id)} />{" "}
                    {p.name} · {formatSoles(p.price_amount)} al mes · {limit(p)}
                  </label>
                ))}
              </fieldset>
              <p className="muted">El precio rige desde la próxima renovación; el límite de puntos de venta, al instante.</p>
              {choose.isError && (
                <p role="alert" className="form-error">
                  {errorMessage(choose.error, {
                    plan_limit: "Tienes más puntos de venta de los que permite ese plan.",
                    validation_failed: "Ese plan ya no está disponible.",
                  })}
                </p>
              )}
              <button type="submit" disabled={!chosen || chosen === s.plan?.id || choose.isPending}>
                Elegir plan
              </button>
            </form>
          )}

          <h2>Medio de pago</h2>
          <p className="muted">
            {s.has_payment_method
              ? "Registrado: las renovaciones se cobran a él."
              : "Aún no hay medio de pago: sin él, la suscripción se suspende al terminar la prueba."}
          </p>
          {checkout.data ? (
            <a className="button" href={checkout.data.checkout_url}>
              Continuar en la página de pago
            </a>
          ) : (
            <button type="button" className="secondary" disabled={checkout.isPending} onClick={() => checkout.mutate()}>
              {s.has_payment_method ? "Cambiar medio de pago" : "Registrar medio de pago"}
            </button>
          )}
          {checkout.isError && <p role="alert" className="form-error">{errorMessage(checkout.error)}</p>}

          <h2>Facturas</h2>
          {s.invoices.length === 0 && <p className="muted">Aún no hay facturas.</p>}
          {s.invoices.length > 0 && (
            <div className="table-scroll">
              <table className="cards">
                <thead>
                  <tr>
                    <th scope="col">Plan</th>
                    <th scope="col">Periodo</th>
                    <th scope="col" className="num">Monto</th>
                    <th scope="col">Estado</th>
                  </tr>
                </thead>
                <tbody>
                  {s.invoices.map((i) => (
                    <tr key={i.id}>
                      <td>{i.plan_name}</td>
                      <td data-label="Periodo">
                        {i.period_start && i.period_end ? `${formatDate(i.period_start)} – ${formatDate(i.period_end)}` : "—"}
                      </td>
                      <td className="num" data-label="Monto">
                        {formatSoles(i.amount)}
                      </td>
                      <td data-label="Estado">
                        {i.status === "paid" ? (
                          <span className="badge">Pagada</span>
                        ) : (
                          <>
                            <span className="badge muted">En cobro</span>
                            {i.attempts > 0 && ` ${i.attempts === 1 ? "1 rechazo" : `${i.attempts} rechazos`}`}
                          </>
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
    </section>
  );
}
