import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { api, errorMessage } from "../../shared/api/client";
import { formatSoles, solesInput } from "../../shared/format";
import { TextField } from "../../shared/ui/fields";
import { Panel } from "../../shared/ui/Panel";

const schema = z.object({
  name: z.string().trim().min(1, { error: "Ingresa el nombre del plan" }),
  price: solesInput("Ingresa el precio en soles, p. ej. 99.90").refine((c) => c > 0, { error: "El precio debe ser mayor que cero" }),
  max: z
    .string()
    .trim()
    .regex(/^([1-9]\d{0,3})?$/, { error: "Ingresa un número de puntos de venta o déjalo vacío" })
    .transform((v) => (v === "" ? null : Number(v))),
});

/** Admin: the plans owners choose from. A plan is never edited: another price is another plan. */
export function PlansPage() {
  const client = useQueryClient();
  const queryKey = ["subscription-plans"];
  const list = useQuery({ queryKey, queryFn: api.listPlans });
  const [adding, setAdding] = useState(false);
  const form = useForm({ resolver: zodResolver(schema), defaultValues: { name: "", price: "", max: "" } });
  const create = useMutation({
    mutationFn: (v: z.output<typeof schema>) => api.createPlan({ name: v.name, price_amount: v.price, max_points_of_sale: v.max }),
    onSuccess: () => {
      form.reset();
      setAdding(false);
      return client.invalidateQueries({ queryKey });
    },
  });
  const toggle = useMutation({
    mutationFn: ({ id, active }: { id: string; active: boolean }) => api.setPlanActive(id, active),
    onSuccess: () => client.invalidateQueries({ queryKey }),
  });
  const errors = form.formState.errors;

  return (
    <section className="split">
      <div>
        <div className="page-head">
          <h1>Planes</h1>
          <button
            type="button"
            aria-expanded={adding}
            onClick={() => {
              create.reset();
              setAdding(true);
            }}
          >
            Nuevo plan
          </button>
        </div>
        <p className="muted">Cada organización empieza con 14 días de prueba y luego elige uno de los planes ofrecidos.</p>
        {list.isPending && <p className="muted">Cargando…</p>}
        {list.isError && <p role="alert" className="form-error">{errorMessage(list.error)}</p>}
        {toggle.isError && <p role="alert" className="form-error">{errorMessage(toggle.error)}</p>}
        {list.data?.length === 0 && <p className="muted">Aún no hay planes.</p>}
        {!!list.data?.length && (
          <div className="table-scroll">
            <table className="cards">
              <thead>
                <tr>
                  <th scope="col">Plan</th>
                  <th scope="col" className="num">Precio mensual</th>
                  <th scope="col" className="num">Puntos de venta</th>
                  <th scope="col">Estado</th>
                  <th scope="col">Acciones</th>
                </tr>
              </thead>
              <tbody>
                {list.data.map((p) => (
                  <tr key={p.id}>
                    <td>{p.name}</td>
                    <td className="num" data-label="Precio mensual">
                      {formatSoles(p.price_amount)}
                    </td>
                    <td className="num" data-label="Puntos de venta">
                      {p.max_points_of_sale ?? "Sin límite"}
                    </td>
                    <td data-label="Estado">
                      <span className={p.active ? "badge" : "badge muted"}>{p.active ? "Ofrecido" : "Retirado"}</span>
                    </td>
                    <td data-label="Acciones">
                      <button
                        type="button"
                        className="quiet"
                        disabled={toggle.isPending}
                        onClick={() => toggle.mutate({ id: p.id, active: !p.active })}
                      >
                        {p.active ? "Retirar" : "Volver a ofrecer"}
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {adding && (
        <Panel label="Nuevo plan" onClose={() => setAdding(false)}>
          <form noValidate onSubmit={form.handleSubmit((v) => create.mutate(v))}>
            <h2>Nuevo plan</h2>
            <TextField label="Nombre" error={errors.name?.message} {...form.register("name")} />
            <TextField label="Precio mensual (S/)" inputMode="decimal" error={errors.price?.message} {...form.register("price")} />
            <TextField
              label="Máximo de puntos de venta"
              inputMode="numeric"
              placeholder="Sin límite"
              error={errors.max?.message}
              {...form.register("max")}
            />
            {create.isError && (
              <p role="alert" className="form-error">
                {errorMessage(create.error, { conflict: "Ya hay un plan con ese nombre." })}
              </p>
            )}
            <button type="submit" disabled={create.isPending}>
              Crear plan
            </button>
          </form>
        </Panel>
      )}
    </section>
  );
}
