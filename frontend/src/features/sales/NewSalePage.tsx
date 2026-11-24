import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRef } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { ApiError, api, errorMessage } from "../../shared/api/client";
import type { CashSession } from "../../shared/api/schemas";
import { useOrganizationId, usePrincipal } from "../../shared/auth/session";
import { formatDateTime, formatDay, formatSoles, formatTime } from "../../shared/format";
import { TextField } from "../../shared/ui/fields";
import { BusinessDayCard } from "../cash/BusinessDayCard";
import { useCurrentBusinessDay } from "../cash/businessDay";
import { useCurrentCashSession } from "../cash/currentSession";
import { OpenRegisterForm } from "../cash/OpenRegisterForm";

const schema = z.object({
  departure_id: z.string().min(1, { error: "Elige una salida" }),
  passenger_count: z
    .string()
    .trim()
    .regex(/^\d{1,4}$/, { error: "Ingresa la cantidad de pasajeros" })
    .transform(Number)
    .refine((n) => n >= 1, { error: "Ingresa al menos un pasajero" }),
});

const plural = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`;

/**
 * The worker's counter, and its landing: it opens the day and the register in
 * place, then sells from the open register. The server sets the fare and holds the seats.
 */
export function NewSalePage() {
  const orgId = useOrganizationId();
  const posId = usePrincipal().point_of_sale_id ?? "";
  const session = useCurrentCashSession();
  const pos = useQuery({
    queryKey: ["organizations", orgId, "points-of-sale", posId],
    queryFn: () => api.getPointOfSale(orgId, posId),
    enabled: posId !== "",
  });

  return (
    <section>
      <header className="page-head">
        <h1>Vender pasajes</h1>
        {pos.data && (
          <p className="muted">
            Punto de venta: <strong>{pos.data.name}</strong>
          </p>
        )}
      </header>
      {session.isPending && <p className="muted">Cargando…</p>}
      {session.isError && <p role="alert" className="form-error">{errorMessage(session.error)}</p>}
      {session.data === null && <OpenShift />}
      {session.data && <Counter session={session.data} />}
    </section>
  );
}

/** Without an open register: what the worker must open first, here instead of a disabled sale. */
function OpenShift() {
  const day = useCurrentBusinessDay();
  if (day.isError) return <p role="alert" className="form-error">{errorMessage(day.error)}</p>;
  if (day.data === null) return <BusinessDayCard day={null} registerOpen={false} />;
  return day.data ? <OpenRegisterForm /> : <p className="muted">Cargando…</p>;
}

function Counter({ session }: { session: CashSession }) {
  const orgId = useOrganizationId();
  const client = useQueryClient();
  const departuresKey = ["organizations", orgId, "departures", "sellable"];
  const reportKey = ["organizations", orgId, "reports", "my-cash-session"];
  const departures = useQuery({ queryKey: departuresKey, queryFn: () => api.sellableDepartures(orgId) });
  // The register's figures come from a projection: they catch up a few seconds after each sale.
  const report = useQuery({ queryKey: reportKey, queryFn: () => api.myCashSession(orgId), refetchInterval: 5000 });
  const form = useForm({ resolver: zodResolver(schema), defaultValues: { departure_id: "", passenger_count: "1" } });
  const picker = useRef<HTMLFieldSetElement>(null);
  // One idempotency key per intended sale: retrying the same sale after a
  // network failure reuses it, so the server never records it twice.
  const pending = useRef<{ key: string; sale: string } | null>(null);

  const sell = useMutation({
    mutationFn: (v: z.output<typeof schema>) => {
      const sale = JSON.stringify([session.id, v.departure_id, v.passenger_count]);
      if (pending.current?.sale !== sale) pending.current = { key: crypto.randomUUID(), sale };
      return api.recordSale(
        orgId,
        { cash_session_id: session.id, departure_id: v.departure_id, passenger_count: v.passenger_count },
        pending.current.key,
      );
    },
    onSuccess: () => {
      pending.current = null;
      form.reset();
      picker.current?.querySelector<HTMLInputElement>("input:not(:disabled)")?.focus(); // the next passenger
    },
    onError: (err) => {
      if (err instanceof ApiError) pending.current = null; // the server answered: trying again is a new sale
    },
    onSettled: () => {
      client.invalidateQueries({ queryKey: departuresKey });
      client.invalidateQueries({ queryKey: reportKey });
    },
  });

  const selected = departures.data?.find((d) => d.id === form.watch("departure_id"));
  const passengers = Number(form.watch("passenger_count")) || 0;
  const seatsLeft = selected ? selected.capacity - selected.sold_count : Infinity;
  const step = (by: number) => form.setValue("passenger_count", String(Math.max(1, passengers + by)));
  const errors = form.formState.errors;
  const byDay = new Map<string, NonNullable<typeof departures.data>>();
  for (const d of departures.data ?? []) {
    const day = formatDay(d.departure_at);
    byDay.set(day, [...(byDay.get(day) ?? []), d]);
  }
  const sold = sell.data && departures.data?.find((d) => d.id === sell.data.departure_id);
  const totals = report.data?.totals;

  return (
    <div className="workspace">
      <form noValidate className="card" onSubmit={form.handleSubmit((v) => sell.mutate(v))}>
        <fieldset className="picker" ref={picker} aria-invalid={errors.departure_id ? true : undefined}>
          <legend>Salida</legend>
          {departures.isPending && <p className="muted">Cargando…</p>}
          {departures.isError && <p role="alert" className="form-error">{errorMessage(departures.error)}</p>}
          {departures.data?.length === 0 && <p className="muted">No hay salidas programadas para vender.</p>}
          {[...byDay].map(([day, list]) => (
            <div key={day} className="picker-day">
              <p>{day}</p>
              {list.map((d) => {
                const available = d.capacity - d.sold_count;
                return (
                  <label key={d.id} className="pick">
                    <input type="radio" value={d.id} disabled={available <= 0} {...form.register("departure_id")} />{" "}
                    <span className="pick-time">{formatTime(d.departure_at)}</span>{" "}
                    <span className="pick-route">{`${d.origin} → ${d.destination}`}</span>{" "}
                    <span className="num">{formatSoles(d.fare_amount)}</span>{" "}
                    <span className="pick-seats">{`${available} disponibles`}</span>
                  </label>
                );
              })}
            </div>
          ))}
          {errors.departure_id && <p className="field-error">{errors.departure_id.message}</p>}
        </fieldset>

        <div className="stepper">
          <button
            type="button"
            className="secondary"
            aria-label="Quitar un pasajero"
            disabled={passengers <= 1}
            onClick={() => step(-1)}
          >
            −
          </button>
          <TextField
            label="Pasajeros"
            inputMode="numeric"
            error={errors.passenger_count?.message}
            {...form.register("passenger_count")}
          />
          <button
            type="button"
            className="secondary"
            aria-label="Agregar un pasajero"
            disabled={passengers >= seatsLeft}
            onClick={() => step(1)}
          >
            +
          </button>
        </div>
        <p className="total">
          <span>Total a cobrar en efectivo</span> <strong>{formatSoles(selected ? selected.fare_amount * passengers : 0)}</strong>
        </p>
        {sell.isError && <p role="alert" className="form-error">{errorMessage(sell.error)}</p>}
        <button type="submit" className="wide" disabled={sell.isPending}>
          Confirmar venta
        </button>
      </form>

      {/* The register stays put on top; each sale's ticket appears under it. */}
      <div className="side">
        <aside className="card" aria-label="Mi caja">
          <h2>Mi caja</h2>
          <p className="stub-row">
            <span>Abierta</span> <span>{formatDateTime(session.opened_at)}</span>
          </p>
          <p className="stub-row">
            <span>Monto inicial</span> <span>{formatSoles(session.opening_amount)}</span>
          </p>
          <p className="stub-row">
            <span>Vendido</span>{" "}
            <span>{totals ? `${plural(totals.sales_count, "venta", "ventas")} · ${formatSoles(totals.total_amount)}` : "—"}</span>
          </p>
        </aside>
        {sell.data && (
          <div className="stub" role="status">
            <div className="stub-head">
              <h2>Venta registrada</h2>
            </div>
            <div className="stub-body">
              {sold && (
                <p className="stub-row">
                  <span>{`${sold.origin} → ${sold.destination}`}</span> <span>{formatDateTime(sold.departure_at)}</span>
                </p>
              )}
              <p className="stub-row">
                <span>{plural(sell.data.passenger_count, "pasajero", "pasajeros")}</span>{" "}
                <span>{formatSoles(sell.data.total_amount)}</span>
              </p>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
