import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { api, errorMessage, type OrganizationProfileInput } from "../../shared/api/client";
import type { Organization } from "../../shared/api/schemas";
import { TextField } from "../../shared/ui/fields";

const text = z.string().trim().max(200, { error: "Máximo 200 caracteres" });
const blankOr = (pattern: RegExp, error: string) => z.string().trim().refine((v) => v === "" || pattern.test(v), { error });

const profileSchema = z.object({
  trade_name: text,
  fiscal_address: text,
  department: text,
  province: text,
  district: text,
  ubigeo: blankOr(/^[0-9]{6}$/, "El ubigeo tiene 6 dígitos"),
  phone: blankOr(/^\+?[0-9]{6,15}$/, "Ingresa un teléfono válido (solo números)"),
  contact_email: z.union([z.literal(""), z.email({ error: "Ingresa un correo válido" })]),
});
const legalSchema = profileSchema.extend({
  legal_name: z.string().trim().min(1, { error: "Ingresa la razón social" }),
  tax_id: blankOr(/^[0-9]{11}$/, "El RUC tiene 11 dígitos"),
});
// The owner neither edits nor sends the legal name and RUC.
const ownerSchema = profileSchema.extend({ legal_name: z.string(), tax_id: z.string() });
type Values = z.input<typeof legalSchema>;

const fields = [
  ["trade_name", "Nombre comercial"],
  ["fiscal_address", "Domicilio fiscal"],
  ["department", "Departamento"],
  ["province", "Provincia"],
  ["district", "Distrito"],
  ["ubigeo", "Ubigeo"],
  ["phone", "Teléfono"],
  ["contact_email", "Correo de contacto"],
] as const;

/**
 * The organization's commercial and contact data. Only the admin (legal) edits
 * the legal name and RUC; the owner's request never carries them.
 */
export function OrganizationProfileForm({ org, legal = false }: { org: Organization; legal?: boolean }) {
  const client = useQueryClient();
  const form = useForm<Values>({
    resolver: zodResolver(legal ? legalSchema : ownerSchema),
    values: {
      legal_name: org.legal_name,
      tax_id: org.tax_id ?? "",
      ...Object.fromEntries(fields.map(([name]) => [name, org[name] ?? ""])),
    } as Values,
    resetOptions: { keepDirtyValues: true },
  });
  const errors = form.formState.errors;
  const save = useMutation({
    mutationFn: (v: Values) => {
      const input = Object.fromEntries(fields.map(([name]) => [name, v[name].trim() || null])) as unknown as OrganizationProfileInput;
      if (legal) {
        input.legal_name = v.legal_name.trim();
        if (v.tax_id.trim()) input.tax_id = v.tax_id.trim(); // absent keeps the RUC
      }
      return api.updateOrganization(org.id, input);
    },
    onSuccess: (saved) => {
      form.reset(form.getValues());
      client.setQueryData(["organizations", org.id], saved);
    },
  });

  return (
    <form noValidate className="card fields-2" onSubmit={form.handleSubmit((v) => save.mutate(v))}>
      <h2>Ficha</h2>
      {legal && (
        <>
          <TextField label="Razón social" error={errors.legal_name?.message} {...form.register("legal_name")} />
          <TextField label="RUC" inputMode="numeric" error={errors.tax_id?.message} {...form.register("tax_id")} />
        </>
      )}
      {fields.map(([name, label]) => (
        <TextField key={name} label={label} error={errors[name]?.message} {...form.register(name)} />
      ))}
      {save.isError && (
        <p role="alert" className="form-error">
          {errorMessage(save.error, { conflict: "Ese RUC ya es de otra organización." })}
        </p>
      )}
      {save.isSuccess && (
        <p role="status" className="form-success">
          Cambios guardados.
        </p>
      )}
      <button type="submit" disabled={save.isPending}>
        Guardar cambios
      </button>
    </form>
  );
}
