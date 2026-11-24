import type { FieldErrors, UseFormRegister } from "react-hook-form";
import { z } from "zod";
import { TextField } from "../../shared/ui/fields";

// The API takes personal data as optional (older users have none); the forms require it.
export const profileSchema = z.object({
  first_name: z.string().trim().min(1, { error: "Ingresa los nombres" }).max(200),
  last_name: z.string().trim().min(1, { error: "Ingresa los apellidos" }).max(200),
  dni: z.string().regex(/^[0-9]{8}$/, { error: "El DNI tiene 8 dígitos" }),
  phone: z.string().regex(/^\+?[0-9]{6,15}$/, { error: "Ingresa un teléfono válido (solo números)" }),
});

export type ProfileValues = z.input<typeof profileSchema>;

export const emptyProfile: ProfileValues = { first_name: "", last_name: "", dni: "", phone: "" };

/** The four personal data fields of a user form whose values include ProfileValues. */
export function ProfileFields<T extends ProfileValues>(props: { register: UseFormRegister<T>; errors: FieldErrors<T> }) {
  // react-hook-form cannot prove these paths exist on a generic T.
  const register = props.register as unknown as UseFormRegister<ProfileValues>;
  const errors = props.errors as FieldErrors<ProfileValues>;
  return (
    <>
      <TextField label="Nombres" autoComplete="off" error={errors.first_name?.message} {...register("first_name")} />
      <TextField label="Apellidos" autoComplete="off" error={errors.last_name?.message} {...register("last_name")} />
      <TextField label="DNI" inputMode="numeric" autoComplete="off" error={errors.dni?.message} {...register("dni")} />
      <TextField label="Teléfono" type="tel" autoComplete="off" error={errors.phone?.message} {...register("phone")} />
    </>
  );
}

/** Names when the user has them; its email otherwise (users created before profiles existed). */
export function displayName(u: { first_name: string | null; last_name: string | null; email: string }): string {
  return [u.first_name, u.last_name].filter(Boolean).join(" ") || u.email;
}

/** Form values (blank for missing) from a user's profile. */
export function profileValues(u: { first_name: string | null; last_name: string | null; dni: string | null; phone: string | null }): ProfileValues {
  return { first_name: u.first_name ?? "", last_name: u.last_name ?? "", dni: u.dni ?? "", phone: u.phone ?? "" };
}

export const statusLabel = (status: "active" | "inactive") => (status === "active" ? "Activo" : "Inactivo");
