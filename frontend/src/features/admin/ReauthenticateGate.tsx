import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient, type Query } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { useForm } from "react-hook-form";
import { Outlet } from "react-router";
import { z } from "zod";
import { ApiError, api, errorMessage } from "../../shared/api/client";
import { TextField } from "../../shared/ui/fields";

const schema = z.object({ password: z.string().min(1, { error: "Ingresa tu contraseña" }) });
const needsPassword = (q: Query) => q.state.error instanceof ApiError && q.state.error.code === "reauthentication_required";

/**
 * Admin reports: when the server asks for a recent password confirmation
 * (it lasts 15 minutes), the pages give way to this form; once confirmed they
 * load again.
 */
export function ReauthenticateGate() {
  const client = useQueryClient();
  const [locked, setLocked] = useState(false);
  useEffect(
    () =>
      client.getQueryCache().subscribe((e) => {
        if (e.type === "updated" && needsPassword(e.query)) setLocked(true);
      }),
    [client],
  );
  const form = useForm({ resolver: zodResolver(schema), defaultValues: { password: "" } });
  const confirm = useMutation({
    mutationFn: (v: z.output<typeof schema>) => api.reauthenticate(v.password),
    onSuccess: async () => {
      form.reset();
      await client.resetQueries({ predicate: needsPassword });
      setLocked(false);
    },
    onError: () => form.resetField("password"),
  });

  if (!locked) return <Outlet />;
  return (
    <section>
      <h1>Ventas y cierres</h1>
      <form noValidate className="card" onSubmit={form.handleSubmit((v) => confirm.mutate(v))}>
        <h2>Confirma tu contraseña</h2>
        <p className="muted">Las ventas de una organización piden confirmar tu contraseña cada 15 minutos.</p>
        <TextField
          label="Contraseña"
          type="password"
          autoComplete="current-password"
          error={form.formState.errors.password?.message}
          {...form.register("password")}
        />
        {confirm.isError && <p role="alert" className="form-error">{errorMessage(confirm.error)}</p>}
        <button type="submit" disabled={confirm.isPending}>
          Confirmar
        </button>
      </form>
    </section>
  );
}
