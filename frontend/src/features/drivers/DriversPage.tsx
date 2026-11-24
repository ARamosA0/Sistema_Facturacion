import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { api, errorMessage, type DriverInput } from "../../shared/api/client";
import { type Driver, licenseCategories } from "../../shared/api/schemas";
import { useOrganizationId } from "../../shared/auth/session";
import { SelectField, TextField } from "../../shared/ui/fields";
import { ProfileFields, emptyProfile, profileSchema, profileValues, statusLabel } from "../workers/ProfileFields";

const schema = profileSchema.extend({
  license_number: z.string().trim().min(1, { error: "Ingresa el número de licencia" }).max(20, { error: "Máximo 20 caracteres" }),
  license_category: z.enum(licenseCategories, { error: "Elige la categoría de licencia" }),
  license_expires_on: z.iso.date({ error: "Ingresa la fecha de vencimiento" }),
});
type Values = z.input<typeof schema>;

const empty: Values = { ...emptyProfile, license_number: "", license_category: "" as never, license_expires_on: "" };
const fields = (d: Driver): DriverInput => ({
  first_name: d.first_name,
  last_name: d.last_name,
  dni: d.dni,
  phone: d.phone,
  license_number: d.license_number,
  license_category: d.license_category,
  license_expires_on: d.license_expires_on,
});

/** Owner: the organization's drivers. They are not users of the platform. */
export function DriversPage() {
  const orgId = useOrganizationId();
  const client = useQueryClient();
  const key = ["organizations", orgId, "drivers"];
  const drivers = useQuery({ queryKey: key, queryFn: () => api.listDrivers(orgId) });
  const [editing, setEditing] = useState<Driver | null>(null);
  const form = useForm<Values>({ resolver: zodResolver(schema), defaultValues: empty });
  const refresh = () => client.invalidateQueries({ queryKey: key });
  const save = useMutation({
    mutationFn: (v: z.output<typeof schema>) => {
      if (!editing) return api.createDriver(orgId, v);
      // The table may have (de)activated it since the form opened.
      const active = drivers.data?.find((d) => d.id === editing.id)?.active ?? editing.active;
      return api.updateDriver(orgId, editing.id, { ...v, active });
    },
    onSuccess: () => {
      setEditing(null);
      form.reset(empty);
      return refresh();
    },
  });
  const toggle = useMutation({
    mutationFn: (d: Driver) => api.updateDriver(orgId, d.id, { ...fields(d), active: !d.active }),
    onSuccess: refresh,
  });
  const edit = (d: Driver) => {
    setEditing(d);
    save.reset();
    form.reset({ ...profileValues(d), license_number: d.license_number, license_category: d.license_category, license_expires_on: d.license_expires_on });
  };
  const errors = form.formState.errors;

  return (
    <section>
      <h1>Conductores</h1>
      {drivers.isPending && <p className="muted">Cargando…</p>}
      {drivers.isError && <p role="alert" className="form-error">{errorMessage(drivers.error)}</p>}
      {toggle.isError && <p role="alert" className="form-error">{errorMessage(toggle.error)}</p>}
      {drivers.data?.length === 0 && <p className="muted">Aún no hay conductores.</p>}
      {!!drivers.data?.length && (
        <div className="table-scroll">
        <table>
          <thead>
            <tr>
              <th scope="col">Nombre</th>
              <th scope="col">DNI</th>
              <th scope="col">Licencia</th>
              <th scope="col">Vence</th>
              <th scope="col">Teléfono</th>
              <th scope="col">Estado</th>
              <th scope="col">Acciones</th>
            </tr>
          </thead>
          <tbody>
            {drivers.data.map((d) => (
              <tr key={d.id}>
                <td>{`${d.first_name} ${d.last_name}`}</td>
                <td>{d.dni}</td>
                <td>{`${d.license_number} · ${d.license_category}`}</td>
                <td>{d.license_expires_on}</td>
                <td>{d.phone}</td>
                <td>{statusLabel(d.active ? "active" : "inactive")}</td>
                <td>
                  <button type="button" className="secondary" onClick={() => edit(d)}>
                    Editar
                  </button>{" "}
                  <button type="button" className="secondary" disabled={toggle.isPending} onClick={() => toggle.mutate(d)}>
                    {d.active ? "Desactivar" : "Activar"}
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        </div>
      )}

      <form noValidate className="card fields-2" onSubmit={form.handleSubmit((v) => save.mutate(v))}>

        <h2>{editing ? `Editar a ${editing.first_name} ${editing.last_name}` : "Nuevo conductor"}</h2>
        <ProfileFields register={form.register} errors={errors} />
        <TextField label="Número de licencia" autoComplete="off" error={errors.license_number?.message} {...form.register("license_number")} />
        <SelectField label="Categoría de licencia" error={errors.license_category?.message} {...form.register("license_category")}>
          <option value="">Selecciona…</option>
          {licenseCategories.map((c) => (
            <option key={c}>{c}</option>
          ))}
        </SelectField>
        <TextField label="Vencimiento de la licencia" type="date" error={errors.license_expires_on?.message} {...form.register("license_expires_on")} />
        {save.isError && (
          <p role="alert" className="form-error">
            {errorMessage(save.error, { conflict: "Ya existe un conductor con ese DNI." })}
          </p>
        )}
        <button type="submit" disabled={save.isPending}>
          {editing ? "Guardar cambios" : "Registrar conductor"}
        </button>
        {editing && (
          <>
            {" "}
            <button
              type="button"
              className="secondary"
              onClick={() => {
                setEditing(null);
                form.reset(empty);
              }}
            >
              Cancelar
            </button>
          </>
        )}
      </form>
    </section>
  );
}
