import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { api, errorMessage } from "../../shared/api/client";
import { useOrganizationId } from "../../shared/auth/session";
import { TextField } from "../../shared/ui/fields";

const schema = z
  .object({
    origin: z.string().trim().min(1, { error: "Ingresa el origen" }),
    destination: z.string().trim().min(1, { error: "Ingresa el destino" }),
  })
  .refine((v) => v.origin.toLowerCase() !== v.destination.toLowerCase(), {
    path: ["destination"],
    error: "El destino debe ser distinto del origen",
  });

export function RoutesPage() {
  const orgId = useOrganizationId();
  const client = useQueryClient();
  const queryKey = ["organizations", orgId, "routes"];
  const list = useQuery({ queryKey, queryFn: () => api.listRoutes(orgId) });
  const form = useForm({ resolver: zodResolver(schema), defaultValues: { origin: "", destination: "" } });
  const create = useMutation({
    mutationFn: (v: z.output<typeof schema>) => api.createRoute(orgId, v.origin, v.destination),
    onSuccess: () => {
      form.reset();
      return client.invalidateQueries({ queryKey });
    },
  });

  return (
    <section>
      <h1>Rutas</h1>
      {list.isPending && <p className="muted">Cargando…</p>}
      {list.isError && <p role="alert" className="form-error">{errorMessage(list.error)}</p>}
      {list.data && list.data.length === 0 && <p className="muted">Aún no hay rutas.</p>}
      {list.data && list.data.length > 0 && (
        <div className="table-scroll">
        <table>
          <thead>
            <tr>
              <th scope="col">Origen</th>
              <th scope="col">Destino</th>
            </tr>
          </thead>
          <tbody>
            {list.data.map((r) => (
              <tr key={r.id}>
                <td>{r.origin}</td>
                <td>{r.destination}</td>
              </tr>
            ))}
          </tbody>
        </table>
        </div>
      )}

      <form noValidate className="card" onSubmit={form.handleSubmit((v) => create.mutate(v))}>

        <h2>Nueva ruta</h2>
        <TextField label="Origen" error={form.formState.errors.origin?.message} {...form.register("origin")} />
        <TextField label="Destino" error={form.formState.errors.destination?.message} {...form.register("destination")} />
        {create.isError && (
          <p role="alert" className="form-error">
            {errorMessage(create.error, { conflict: "Ya existe una ruta con ese origen y destino." })}
          </p>
        )}
        <button type="submit" disabled={create.isPending}>
          Crear ruta
        </button>
      </form>
    </section>
  );
}
