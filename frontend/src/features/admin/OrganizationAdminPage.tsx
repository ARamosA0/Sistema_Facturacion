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
import { OrganizationProfileForm } from "../organization/OrganizationProfileForm";
import { ProfileFields, displayName, emptyProfile, profileSchema, statusLabel } from "../workers/ProfileFields";

const roleLabel = { admin: "Administrador", owner: "Propietario", worker: "Trabajador" } as const;

/** Admin: one organization's profile (legal name and RUC included), points of sale and users. */
export function OrganizationAdminPage() {
  const orgId = useOrganizationId();
  const org = useQuery({ queryKey: ["organizations", orgId], queryFn: () => api.getOrganization(orgId) });
  const points = useQuery({ queryKey: ["organizations", orgId, "points-of-sale"], queryFn: () => api.listPointsOfSale(orgId) });
  const users = useQuery({ queryKey: ["organizations", orgId, "users", {}], queryFn: () => api.listUsers(orgId) });

  const [adding, setAdding] = useState(false);
  const [created, setCreated] = useState("");

  return (
    <section className="split">
      <div>
        <p className="crumb">
          <Link to="/organizations">Organizaciones</Link>
        </p>
        <div className="page-head">
          <h1>{org.data?.legal_name ?? "Organización"}</h1>
          <p className="end actions">
            <Link className="button" to="reports/days">
              Ventas y cierres
            </Link>
            <Link className="button" to="workers">
              Crear trabajador
            </Link>
          </p>
        </div>
        {org.isError && <p role="alert" className="form-error">{errorMessage(org.error)}</p>}
        {org.data && <OrganizationProfileForm org={org.data} legal />}

        <h2>Puntos de venta</h2>
        {points.isError && <p role="alert" className="form-error">{errorMessage(points.error)}</p>}
        {points.data?.length === 0 && <p className="muted">Aún no hay puntos de venta.</p>}
        {!!points.data?.length && (
          <div className="table-scroll">
            <table className="cards">
              <thead>
                <tr>
                  <th scope="col">Nombre</th>
                </tr>
              </thead>
              <tbody>
                {points.data.map((p) => (
                  <tr key={p.id}>
                    <td>{p.name}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        <div className="section-head">
          <h2>Usuarios</h2>
          <button type="button" className="secondary" aria-expanded={adding} onClick={() => setAdding(true)}>
            Nuevo propietario
          </button>
        </div>
        {created && (
          <p role="status" className="form-success">
            Propietario {created} creado.
          </p>
        )}
        {users.isError && <p role="alert" className="form-error">{errorMessage(users.error)}</p>}
        {!!users.data?.length && (
          <div className="table-scroll">
            <table className="cards">
              <thead>
                <tr>
                  <th scope="col">Nombre</th>
                  <th scope="col">Rol</th>
                  <th scope="col">Correo</th>
                  <th scope="col">Estado</th>
                </tr>
              </thead>
              <tbody>
                {users.data.map((u) => (
                  <tr key={u.id}>
                    <td>{displayName(u)}</td>
                    <td data-label="Rol">{roleLabel[u.role]}</td>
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
        <Panel label="Nuevo propietario" onClose={() => setAdding(false)}>
          <NewOwnerForm
            onCreated={(email) => {
              setCreated(email);
              setAdding(false);
            }}
          />
        </Panel>
      )}
    </section>
  );
}

const ownerSchema = profileSchema.extend({
  email: z.email({ error: "Ingresa un correo válido" }),
  password: z
    .string()
    .min(12, { error: "La contraseña debe tener al menos 12 caracteres" })
    .max(128, { error: "La contraseña no puede superar 128 caracteres" }),
});

function NewOwnerForm({ onCreated }: { onCreated: (email: string) => void }) {
  const orgId = useOrganizationId();
  const client = useQueryClient();
  const form = useForm({ resolver: zodResolver(ownerSchema), defaultValues: { email: "", password: "", ...emptyProfile } });
  const create = useMutation({
    mutationFn: (v: z.output<typeof ownerSchema>) => api.createOwner(orgId, v),
    onSuccess: (owner) => {
      form.reset();
      onCreated(owner.email);
      return client.invalidateQueries({ queryKey: ["organizations", orgId, "users"] });
    },
  });
  const errors = form.formState.errors;

  return (
    <form noValidate aria-label="Nuevo propietario" onSubmit={form.handleSubmit((v) => create.mutate(v))}>
      <h2>Nuevo propietario</h2>
      <TextField label="Correo" type="email" error={errors.email?.message} {...form.register("email")} />
      <TextField label="Contraseña" type="password" autoComplete="new-password" error={errors.password?.message} {...form.register("password")} />
      <ProfileFields register={form.register} errors={errors} />
      {create.isError && (
        <p role="alert" className="form-error">
          {errorMessage(create.error, { conflict: "Ya existe un usuario con ese correo." })}
        </p>
      )}
      <button type="submit" disabled={create.isPending}>
        Crear propietario
      </button>
    </form>
  );
}
