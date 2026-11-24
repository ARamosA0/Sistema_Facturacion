import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { Link } from "react-router";
import { z } from "zod";
import { api, errorMessage } from "../../shared/api/client";
import { TextField } from "../../shared/ui/fields";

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
  const create = useMutation({
    mutationFn: (v: z.output<typeof schema>) =>
      api.createOrganization({
        legal_name: v.legal_name,
        tax_id: v.tax_id === "" ? null : v.tax_id,
        owner: { email: v.owner_email, password: v.owner_password },
      }),
    onSuccess: () => {
      form.reset();
      return client.invalidateQueries({ queryKey: ["organizations"] });
    },
  });

  return (
    <section>
      <h1>Organizaciones</h1>
      {orgs.isPending && <p className="muted">Cargando…</p>}
      {orgs.isError && <p role="alert" className="form-error">{errorMessage(orgs.error)}</p>}
      {orgs.data && orgs.data.length === 0 && <p className="muted">Aún no hay organizaciones.</p>}
      {orgs.data && orgs.data.length > 0 && (
        <div className="table-scroll">
        <table>
          <thead>
            <tr>
              <th scope="col">Razón social</th>
              <th scope="col">RUC</th>
            </tr>
          </thead>
          <tbody>
            {orgs.data.map((o) => (
              <tr key={o.id}>
                <td>
                  <Link to={o.id}>{o.legal_name}</Link>
                </td>
                <td>{o.tax_id ?? "—"}</td>
              </tr>
            ))}
          </tbody>
        </table>
        </div>
      )}

      <form noValidate className="card" onSubmit={form.handleSubmit((v) => create.mutate(v))}>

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
        {create.isSuccess && (
          <p role="status" className="form-success">
            Organización {create.data.organization.legal_name} creada; su propietario es {create.data.owner.email}.
          </p>
        )}
        <button type="submit" disabled={create.isPending}>
          Crear organización
        </button>
      </form>
    </section>
  );
}
