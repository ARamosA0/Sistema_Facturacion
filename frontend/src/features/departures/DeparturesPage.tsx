import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { api, errorMessage } from "../../shared/api/client";
import type { Departure } from "../../shared/api/schemas";
import { useOrganizationId } from "../../shared/auth/session";
import { formatDateTime, formatSoles, toCents } from "../../shared/format";
import { SelectField, TextField } from "../../shared/ui/fields";
import { Panel } from "../../shared/ui/Panel";
import { DepartureDrivers } from "./DepartureDrivers";

const capacityError = "Ingresa una capacidad entre 1 y 1000";

const schema = z.object({
  route_id: z.string().min(1, { error: "Elige una ruta" }),
  departure_at: z.string().refine((v) => new Date(v).getTime() > Date.now(), { error: "La salida debe ser futura" }),
  fare: z
    .string()
    .trim()
    .regex(/^\d{1,6}(\.\d{1,2})?$/, { error: "Ingresa la tarifa en soles, p. ej. 45.00" })
    .transform(toCents)
    .refine((c) => c > 0, { error: "La tarifa debe ser mayor que cero" }),
  capacity: z
    .string()
    .trim()
    .regex(/^\d{1,4}$/, { error: capacityError })
    .transform(Number)
    .refine((n) => n >= 1 && n <= 1000, { error: capacityError }),
});

export function DeparturesPage() {
  const orgId = useOrganizationId();
  const client = useQueryClient();
  const departuresKey = ["organizations", orgId, "departures"];
  const routes = useQuery({ queryKey: ["organizations", orgId, "routes"], queryFn: () => api.listRoutes(orgId) });
  const departures = useQuery({ queryKey: departuresKey, queryFn: () => api.listDepartures(orgId) });
  const form = useForm({
    resolver: zodResolver(schema),
    defaultValues: { route_id: "", departure_at: "", fare: "", capacity: "" },
  });
  // The panel beside the list: the new departure's form or one departure's drivers.
  const [panel, setPanel] = useState<"new" | Departure | null>(null);
  const create = useMutation({
    mutationFn: (v: z.output<typeof schema>) =>
      api.createDeparture(orgId, {
        route_id: v.route_id,
        departure_at: new Date(v.departure_at).toISOString(),
        fare_amount: v.fare,
        capacity: v.capacity,
      }),
    onSuccess: () => {
      form.reset();
      setPanel(null);
      return client.invalidateQueries({ queryKey: departuresKey });
    },
  });
  const routeName = new Map(routes.data?.map((r) => [r.id, `${r.origin} → ${r.destination}`]));
  const errors = form.formState.errors;
  const label = (d: Departure) => `${routeName.get(d.route_id) ?? ""} ${formatDateTime(d.departure_at)}`;
  const count = departures.data?.length ?? 0;

  return (
    <section className="split">
      <div>
        <div className="page-head">
          <h1>Salidas</h1>
          {count > 0 && <p className="muted">{count === 1 ? "1 salida programada" : `${count} salidas programadas`}</p>}
          <button
            type="button"
            aria-expanded={panel === "new"}
            onClick={() => {
              create.reset();
              setPanel("new");
            }}
          >
            Nueva salida
          </button>
        </div>
        {create.isSuccess && (
          <p role="status" className="form-success">
            Salida programada.
          </p>
        )}
        {departures.isPending && <p className="muted">Cargando…</p>}
        {departures.isError && <p role="alert" className="form-error">{errorMessage(departures.error)}</p>}
        {departures.data?.length === 0 && <p className="muted">Aún no hay salidas programadas.</p>}
        {routes.data?.length === 0 && <p className="muted">Primero crea una ruta.</p>}
        {count > 0 && (
          <div className="table-scroll">
            <table className="cards">
              <thead>
                <tr>
                  <th scope="col">Ruta</th>
                  <th scope="col">Salida</th>
                  <th scope="col" className="num">Tarifa</th>
                  <th scope="col" className="num">Capacidad</th>
                  <th scope="col" className="num">Vendidos</th>
                  <th scope="col" className="num">Disponibles</th>
                  <th scope="col">Conductores</th>
                </tr>
              </thead>
              <tbody>
                {departures.data!.map((d) => (
                  <tr key={d.id} className={d.id === create.data?.id ? "fresh" : undefined}>
                    <td>{routeName.get(d.route_id) ?? "—"}</td>
                    <td data-label="Salida">{formatDateTime(d.departure_at)}</td>
                    <td className="num" data-label="Tarifa">
                      {formatSoles(d.fare_amount)}
                    </td>
                    <td className="num" data-label="Capacidad">
                      {d.capacity}
                    </td>
                    <td className="num" data-label="Vendidos">
                      {d.sold_count}
                    </td>
                    <td className="num" data-label="Disponibles">
                      {d.capacity - d.sold_count}
                    </td>
                    <td>
                      <button
                        type="button"
                        className="secondary"
                        aria-expanded={panel !== "new" && panel?.id === d.id}
                        onClick={() => setPanel(d)}
                      >
                        Conductores
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {panel === "new" && (
        <Panel label="Nueva salida" onClose={() => setPanel(null)}>
          <form noValidate onSubmit={form.handleSubmit((v) => create.mutate(v))}>
            <h2>Nueva salida</h2>
            <SelectField label="Ruta" error={errors.route_id?.message} {...form.register("route_id")}>
              <option value="">Selecciona…</option>
              {routes.data?.map((r) => (
                <option key={r.id} value={r.id}>
                  {routeName.get(r.id)}
                </option>
              ))}
            </SelectField>
            <TextField
              label="Fecha y hora de salida"
              type="datetime-local"
              error={errors.departure_at?.message}
              {...form.register("departure_at")}
            />
            <TextField label="Tarifa (S/)" inputMode="decimal" error={errors.fare?.message} {...form.register("fare")} />
            <TextField label="Capacidad" inputMode="numeric" error={errors.capacity?.message} {...form.register("capacity")} />
            {create.isError && (
              <p role="alert" className="form-error">
                {errorMessage(create.error)}
              </p>
            )}
            <button type="submit" disabled={create.isPending}>
              Programar salida
            </button>
          </form>
        </Panel>
      )}
      {panel && panel !== "new" && (
        <Panel key={panel.id} label="Conductores de la salida" onClose={() => setPanel(null)}>
          <DepartureDrivers departureId={panel.id} label={label(panel)} />
        </Panel>
      )}
    </section>
  );
}
