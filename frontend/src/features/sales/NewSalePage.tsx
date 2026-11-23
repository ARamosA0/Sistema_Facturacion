import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRef } from "react";
import { useForm } from "react-hook-form";
import { Link } from "react-router";
import { z } from "zod";
import { ApiError, api, errorMessage } from "../../shared/api/client";
import { useOrganizationId } from "../../shared/auth/session";
import { formatDateTime, formatSoles } from "../../shared/format";
import { SelectField, TextField } from "../../shared/ui/fields";
import { useCurrentCashSession } from "../cash/currentSession";

const schema = z.object({
  departure_id: z.string().min(1, { error: "Elige una salida" }),
  passenger_count: z
    .string()
    .trim()
    .regex(/^\d{1,4}$/, { error: "Ingresa la cantidad de pasajeros" })
    .transform(Number)
    .refine((n) => n >= 1, { error: "Ingresa al menos un pasajero" }),
});

/** Cash sale from the worker's open register. The server sets the fare and holds the seats. */
export function NewSalePage() {
  const orgId = useOrganizationId();
  const client = useQueryClient();
  const session = useCurrentCashSession();
  const departuresKey = ["organizations", orgId, "departures", "sellable"];
  const departures = useQuery({ queryKey: departuresKey, queryFn: () => api.sellableDepartures(orgId) });
  const form = useForm({ resolver: zodResolver(schema), defaultValues: { departure_id: "", passenger_count: "1" } });
  // One idempotency key per intended sale: retrying the same sale after a
  // network failure reuses it, so the server never records it twice.
  const pending = useRef<{ key: string; sale: string } | null>(null);

  const sell = useMutation({
    mutationFn: ({ sessionId, v }: { sessionId: string; v: z.output<typeof schema> }) => {
      const sale = JSON.stringify([sessionId, v.departure_id, v.passenger_count]);
      if (pending.current?.sale !== sale) pending.current = { key: crypto.randomUUID(), sale };
      return api.recordSale(
        orgId,
        { cash_session_id: sessionId, departure_id: v.departure_id, passenger_count: v.passenger_count },
        pending.current.key,
      );
    },
    onSuccess: () => {
      pending.current = null;
      form.reset();
    },
    onError: (err) => {
      if (err instanceof ApiError) pending.current = null; // the server answered: trying again is a new sale
    },
    onSettled: () => client.invalidateQueries({ queryKey: departuresKey }),
  });

  const selected = departures.data?.find((d) => d.id === form.watch("departure_id"));
  const passengers = Number(form.watch("passenger_count")) || 0;
  const errors = form.formState.errors;

  return (
    <section>
      <h1>Vender pasajes</h1>
      {session.data === null && (
        <p role="alert" className="form-error">
          Abre tu caja para vender. <Link to="/cash">Ir a caja</Link>
        </p>
      )}
      {departures.isError && <p role="alert" className="form-error">{errorMessage(departures.error)}</p>}
      {departures.data && departures.data.length === 0 && <p className="muted">No hay salidas programadas para vender.</p>}

      <form
        noValidate
        className="card"
        onSubmit={form.handleSubmit((v) => session.data && sell.mutate({ sessionId: session.data.id, v }))}
      >
        <SelectField label="Salida" error={errors.departure_id?.message} {...form.register("departure_id")}>
          <option value="">Selecciona…</option>
          {departures.data?.map((d) => {
            const available = d.capacity - d.sold_count;
            return (
              <option key={d.id} value={d.id} disabled={available <= 0}>
                {`${d.origin} → ${d.destination} · ${formatDateTime(d.departure_at)} · ${formatSoles(d.fare_amount)} · ${available} disponibles`}
              </option>
            );
          })}
        </SelectField>
        <TextField label="Pasajeros" inputMode="numeric" error={errors.passenger_count?.message} {...form.register("passenger_count")} />
        {selected && (
          <p>
            Total a cobrar en efectivo: <strong>{formatSoles(selected.fare_amount * passengers)}</strong>
          </p>
        )}
        {sell.isError && <p role="alert" className="form-error">{errorMessage(sell.error)}</p>}
        {sell.isSuccess && (
          <p role="status">
            Venta registrada: {sell.data.passenger_count} pasajero(s), total {formatSoles(sell.data.total_amount)}.
          </p>
        )}
        <button type="submit" disabled={!session.data || sell.isPending}>
          Confirmar venta
        </button>
      </form>
    </section>
  );
}
