import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { Link } from "react-router";
import { z } from "zod";
import { api, errorMessage } from "../../shared/api/client";
import { useOrganizationId } from "../../shared/auth/session";
import { TextField } from "../../shared/ui/fields";
import { Panel } from "../../shared/ui/Panel";

const schema = z.object({ name: z.string().trim().min(1, { error: "Ingresa un nombre" }) });

export function PointsOfSalePage() {
  const orgId = useOrganizationId();
  const client = useQueryClient();
  const queryKey = ["organizations", orgId, "points-of-sale"];
  const list = useQuery({ queryKey, queryFn: () => api.listPointsOfSale(orgId) });
  const form = useForm({ resolver: zodResolver(schema), defaultValues: { name: "" } });
  const [adding, setAdding] = useState(false);
  const create = useMutation({
    mutationFn: (v: z.output<typeof schema>) => api.createPointOfSale(orgId, v.name),
    onSuccess: () => {
      form.reset();
      setAdding(false);
      return client.invalidateQueries({ queryKey });
    },
  });
  const count = list.data?.length ?? 0;

  return (
    <section className="split">
      <div>
        <div className="page-head">
          <h1>Puntos de venta</h1>
          {count > 0 && <p className="muted">{count === 1 ? "1 punto de venta" : `${count} puntos de venta`}</p>}
          <button
            type="button"
            aria-expanded={adding}
            onClick={() => {
              create.reset();
              setAdding(true);
            }}
          >
            Nuevo punto de venta
          </button>
        </div>
        {create.isSuccess && (
          <p role="status" className="form-success">
            Punto de venta creado.
          </p>
        )}
        {list.isPending && <p className="muted">Cargando…</p>}
        {list.isError && <p role="alert" className="form-error">{errorMessage(list.error)}</p>}
        {list.data?.length === 0 && <p className="muted">Aún no hay puntos de venta.</p>}
        {count > 0 && (
          <div className="table-scroll">
            <table>
              <thead>
                <tr>
                  <th scope="col">Nombre</th>
                </tr>
              </thead>
              <tbody>
                {list.data!.map((p) => (
                  <tr key={p.id} className={p.id === create.data?.id ? "fresh" : undefined}>
                    <td>
                      <Link to={`/points-of-sale/${p.id}`}>{p.name}</Link>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {adding && (
        <Panel label="Nuevo punto de venta" onClose={() => setAdding(false)}>
          <form noValidate onSubmit={form.handleSubmit((v) => create.mutate(v))}>
            <h2>Nuevo punto de venta</h2>
            <TextField label="Nombre" error={form.formState.errors.name?.message} {...form.register("name")} />
            {create.isError && (
              <p role="alert" className="form-error">
                {errorMessage(create.error, { conflict: "Ya existe un punto de venta con ese nombre." })}
              </p>
            )}
            <button type="submit" disabled={create.isPending}>
              Crear punto de venta
            </button>
          </form>
        </Panel>
      )}
    </section>
  );
}
