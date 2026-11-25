import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { api, errorMessage, type DriverInput } from "../../shared/api/client";
import { type Driver, licenseCategories } from "../../shared/api/schemas";
import { useOrganizationId } from "../../shared/auth/session";
import { SelectField, TextField } from "../../shared/ui/fields";
import { Panel } from "../../shared/ui/Panel";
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
  // The panel holds the new driver's form or one driver's, to edit.
  const [panel, setPanel] = useState<"new" | Driver | null>(null);
  const editing = panel === "new" ? null : panel;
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
      setPanel(null);
      form.reset(empty);
      return refresh();
    },
  });
  const toggle = useMutation({
    mutationFn: (d: Driver) => api.updateDriver(orgId, d.id, { ...fields(d), active: !d.active }),
    onSuccess: refresh,
  });
  const open = (d: Driver | "new") => {
    setPanel(d);
    save.reset();
    form.reset(
      d === "new"
        ? empty
        : { ...profileValues(d), license_number: d.license_number, license_category: d.license_category, license_expires_on: d.license_expires_on },
    );
  };
  const count = drivers.data?.length ?? 0;
  const errors = form.formState.errors;

  return (
    <section className="split">
      <div>
        <div className="page-head">
          <h1>Conductores</h1>
          {count > 0 && <p className="muted">{count === 1 ? "1 conductor" : `${count} conductores`}</p>}
          <button type="button" aria-expanded={panel === "new"} onClick={() => open("new")}>
            Nuevo conductor
          </button>
        </div>
        {drivers.isPending && <p className="muted">Cargando…</p>}
        {drivers.isError && <p role="alert" className="form-error">{errorMessage(drivers.error)}</p>}
        {toggle.isError && <p role="alert" className="form-error">{errorMessage(toggle.error)}</p>}
        {drivers.data?.length === 0 && <p className="muted">Aún no hay conductores.</p>}
        {!!drivers.data?.length && (
          <div className="table-scroll">
          <table className="cards">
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
                  <td data-label="DNI">{d.dni}</td>
                  <td data-label="Licencia">{`${d.license_number} · ${d.license_category}`}</td>
                  <td data-label="Vence">{d.license_expires_on}</td>
                  <td data-label="Teléfono">{d.phone}</td>
                  <td data-label="Estado">{statusLabel(d.active ? "active" : "inactive")}</td>
                  <td>
                    <button type="button" className="secondary" aria-expanded={editing?.id === d.id} onClick={() => open(d)}>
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

      </div>

      {panel && (
        <Panel
          key={editing?.id ?? "new"}
          label={editing ? `Editar a ${editing.first_name} ${editing.last_name}` : "Nuevo conductor"}
          onClose={() => setPanel(null)}
        >
          <form noValidate onSubmit={form.handleSubmit((v) => save.mutate(v))}>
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
          </form>
        </Panel>
      )}
    </section>
  );
}
