import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { api, errorMessage } from "../../shared/api/client";
import { useOrganizationId } from "../../shared/auth/session";
import { SelectField, TextField } from "../../shared/ui/fields";

const capacityError = "Ingresa una capacidad entre 1 y 1000";

// Exact string arithmetic: "45.5" → 4550 céntimos, no floating point.
function toCents(soles: string): number {
  const [whole, fraction = ""] = soles.split(".");
  return Number(whole) * 100 + Number(fraction.padEnd(2, "0"));
}

const soles = (cents: number) => `S/ ${(cents / 100).toFixed(2)}`;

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
      return client.invalidateQueries({ queryKey: departuresKey });
    },
  });
  const routeName = new Map(routes.data?.map((r) => [r.id, `${r.origin} → ${r.destination}`]));
  const errors = form.formState.errors;

  return (
    <section>
      <h1>Salidas</h1>
      {departures.isPending && <p className="muted">Cargando…</p>}
      {departures.isError && <p role="alert" className="form-error">{errorMessage(departures.error)}</p>}
      {departures.data && departures.data.length === 0 && <p className="muted">Aún no hay salidas programadas.</p>}
      {departures.data && departures.data.length > 0 && (
        <table>
          <thead>
            <tr>
              <th scope="col">Ruta</th>
              <th scope="col">Salida</th>
              <th scope="col">Tarifa</th>
              <th scope="col">Capacidad</th>
              <th scope="col">Vendidos</th>
              <th scope="col">Disponibles</th>
            </tr>
          </thead>
          <tbody>
            {departures.data.map((d) => (
              <tr key={d.id}>
                <td>{routeName.get(d.route_id) ?? "—"}</td>
                <td>{new Date(d.departure_at).toLocaleString("es-PE", { dateStyle: "medium", timeStyle: "short" })}</td>
                <td>{soles(d.fare_amount)}</td>
                <td>{d.capacity}</td>
                <td>{d.sold_count}</td>
                <td>{d.capacity - d.sold_count}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}

      <h2>Nueva salida</h2>
      {routes.data && routes.data.length === 0 && <p className="muted">Primero crea una ruta.</p>}
      <form noValidate className="card" onSubmit={form.handleSubmit((v) => create.mutate(v))}>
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
    </section>
  );
}
