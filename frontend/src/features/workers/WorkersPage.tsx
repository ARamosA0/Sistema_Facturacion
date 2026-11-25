import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { Link } from "react-router";
import { z } from "zod";
import { api, errorMessage } from "../../shared/api/client";
import { useOrganizationId, usePrincipal } from "../../shared/auth/session";
import { SelectField, TextField } from "../../shared/ui/fields";
import { Panel } from "../../shared/ui/Panel";
import { ProfileFields, displayName, emptyProfile, profileSchema, statusLabel } from "./ProfileFields";

const schema = profileSchema.extend({
  email: z.email({ error: "Ingresa un correo válido" }),
  password: z
    .string()
    .min(12, { error: "La contraseña debe tener al menos 12 caracteres" })
    .max(128, { error: "La contraseña no puede superar 128 caracteres" }),
  point_of_sale_id: z.uuid({ error: "Selecciona un punto de venta" }),
});

/** Owner: the organization's workers, each assigned to exactly one point of sale, and new ones. */
export function WorkersPage() {
  const orgId = useOrganizationId();
  const points = useQuery({
    queryKey: ["organizations", orgId, "points-of-sale"],
    queryFn: () => api.listPointsOfSale(orgId),
  });
  const form = useForm({
    resolver: zodResolver(schema),
    defaultValues: { email: "", password: "", point_of_sale_id: "", ...emptyProfile },
  });
  const { errors } = form.formState;
  const client = useQueryClient();
  const usersKey = ["organizations", orgId, "users", {}];
  const users = useQuery({ queryKey: usersKey, queryFn: () => api.listUsers(orgId) });
  const [adding, setAdding] = useState(false);
  const create = useMutation({
    // The organization comes from the session; the request body never carries it.
    mutationFn: (v: z.output<typeof schema>) => api.createWorker(orgId, v),
    onSuccess: () => {
      form.reset();
      setAdding(false);
      return client.invalidateQueries({ queryKey: usersKey });
    },
  });
  const noPoints = points.data?.length === 0;
  const pointName = new Map(points.data?.map((p) => [p.id, p.name]));
  const workers = users.data?.filter((u) => u.role === "worker");
  const linked = usePrincipal().role === "owner"; // a worker's page is the owner's route; the admin reads the list

  return (
    <section className="split">
      <div>
        <div className="page-head">
          <h1>Trabajadores</h1>
          {!!workers?.length && <p className="muted">{workers.length === 1 ? "1 trabajador" : `${workers.length} trabajadores`}</p>}
          <button
            type="button"
            aria-expanded={adding}
            disabled={!points.data?.length}
            onClick={() => {
              create.reset();
              setAdding(true);
            }}
          >
            Nuevo trabajador
          </button>
        </div>
        {points.isError && <p role="alert" className="form-error">{errorMessage(points.error)}</p>}
        {users.isError && <p role="alert" className="form-error">{errorMessage(users.error)}</p>}
        {noPoints && (
          <p className="muted">
            Crea primero un punto de venta en <Link to="/points-of-sale">Puntos de venta</Link>.
          </p>
        )}
        {create.isSuccess && (
          <p role="status" className="form-success">
            Trabajador {create.data.email} creado.
          </p>
        )}
        {workers?.length === 0 && !noPoints && <p className="muted">Aún no hay trabajadores.</p>}
        {!!workers?.length && (
          <div className="table-scroll">
            <table className="cards">
              <thead>
                <tr>
                  <th scope="col">Nombre</th>
                  <th scope="col">Punto de venta</th>
                  <th scope="col">Correo</th>
                  <th scope="col">Estado</th>
                </tr>
              </thead>
              <tbody>
                {workers.map((u) => (
                  <tr key={u.id} className={u.id === create.data?.id ? "fresh" : undefined}>
                    <td>
                      {linked ? <Link to={`/workers/${u.id}`}>{displayName(u)}</Link> : displayName(u)}
                    </td>
                    <td data-label="Punto de venta">{(u.point_of_sale_id && pointName.get(u.point_of_sale_id)) ?? "—"}</td>
                    <td data-label="Correo">{u.email}</td>
                    <td data-label="Estado">{statusLabel(u.status)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {adding && (
        <Panel label="Nuevo trabajador" onClose={() => setAdding(false)}>
          <form noValidate onSubmit={form.handleSubmit((v) => create.mutate(v))}>
            <h2>Nuevo trabajador</h2>
            <TextField label="Correo" type="email" error={errors.email?.message} {...form.register("email")} />
            <TextField
              label="Contraseña"
              type="password"
              autoComplete="new-password"
              error={errors.password?.message}
              {...form.register("password")}
            />
            <SelectField label="Punto de venta" error={errors.point_of_sale_id?.message} {...form.register("point_of_sale_id")}>
              <option value="">Selecciona…</option>
              {points.data?.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name}
                </option>
              ))}
            </SelectField>
            <ProfileFields register={form.register} errors={errors} />
            {create.isError && (
              <p role="alert" className="form-error">
                {errorMessage(create.error, { conflict: "Ya existe un usuario con ese correo." })}
              </p>
            )}
            <button type="submit" disabled={create.isPending}>
              Crear trabajador
            </button>
          </form>
        </Panel>
      )}
    </section>
  );
}
