import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { Link } from "react-router";
import { z } from "zod";
import { api, errorMessage } from "../../shared/api/client";
import { TextField } from "../../shared/ui/fields";
import { Panel } from "../../shared/ui/Panel";

const schema = z.object({
  legal_name: z.string().trim().min(1, { error: "Ingresa la razón social" }),
  tax_id: z.string().trim().regex(/^(\d{11})?$/, { error: "El RUC debe tener 11 dígitos" }),
  owner_email: z.email({ error: "Ingresa un correo válido" }),
  owner_password: z
    .string()
    .min(12, { error: "La contraseña debe tener al menos 12 caracteres" })
    .max(128, { error: "La contraseña no puede superar 128 caracteres" }),
});

/** Platform admin: every organization, and onboarding of new ones with their owner. */
export function OrganizationsPage() {
  const client = useQueryClient();
  const orgs = useQuery({ queryKey: ["organizations"], queryFn: api.listOrganizations });
  const form = useForm({
    resolver: zodResolver(schema),
    defaultValues: { legal_name: "", tax_id: "", owner_email: "", owner_password: "" },
  });
  const { errors } = form.formState;
  const [adding, setAdding] = useState(false);
  const create = useMutation({
    mutationFn: (v: z.output<typeof schema>) =>
      api.createOrganization({
        legal_name: v.legal_name,
        tax_id: v.tax_id === "" ? null : v.tax_id,
        owner: { email: v.owner_email, password: v.owner_password },
      }),
    onSuccess: () => {
      form.reset();
      setAdding(false);
      return client.invalidateQueries({ queryKey: ["organizations"] });
    },
  });
  const count = orgs.data?.length ?? 0;

  return (
    <section className="split">
      <div>
        <div className="page-head">
          <h1>Organizaciones</h1>
          {count > 0 && <p className="muted">{count === 1 ? "1 organización" : `${count} organizaciones`}</p>}
          <button
            type="button"
            aria-expanded={adding}
            onClick={() => {
              create.reset();
              setAdding(true);
            }}
          >
            Nueva organización
          </button>
        </div>
        {create.isSuccess && (
          <p role="status" className="form-success">
            Organización {create.data.organization.legal_name} creada; su propietario es {create.data.owner.email}.
          </p>
        )}
        {orgs.isPending && <p className="muted">Cargando…</p>}
        {orgs.isError && <p role="alert" className="form-error">{errorMessage(orgs.error)}</p>}
        {orgs.data?.length === 0 && <p className="muted">Aún no hay organizaciones.</p>}
        {count > 0 && (
          <div className="table-scroll">
            <table className="cards">
              <thead>
                <tr>
                  <th scope="col">Razón social</th>
                  <th scope="col">RUC</th>
                </tr>
              </thead>
              <tbody>
                {orgs.data!.map((o) => (
                  <tr key={o.id} className={o.id === create.data?.organization.id ? "fresh" : undefined}>
                    <td>
                      <Link to={o.id}>{o.legal_name}</Link>
                    </td>
                    <td data-label="RUC">{o.tax_id ?? "—"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {adding && (
        <Panel label="Nueva organización" onClose={() => setAdding(false)}>
          <form noValidate onSubmit={form.handleSubmit((v) => create.mutate(v))}>
            <h2>Nueva organización</h2>
            <TextField label="Razón social" error={errors.legal_name?.message} {...form.register("legal_name")} />
            <TextField label="RUC (opcional)" inputMode="numeric" error={errors.tax_id?.message} {...form.register("tax_id")} />
            <TextField label="Correo del propietario" type="email" error={errors.owner_email?.message} {...form.register("owner_email")} />
            <TextField
              label="Contraseña del propietario"
              type="password"
              autoComplete="new-password"
              error={errors.owner_password?.message}
              {...form.register("owner_password")}
            />
            {create.isError && (
              <p role="alert" className="form-error">
                {errorMessage(create.error, { conflict: "Ya existe una organización con ese RUC o un usuario con ese correo." })}
              </p>
            )}
            <button type="submit" disabled={create.isPending}>
              Crear organización
            </button>
          </form>
        </Panel>
      )}
    </section>
  );
}
