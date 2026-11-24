import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { Navigate } from "react-router";
import { z } from "zod";
import { ApiError, errorMessage } from "../../shared/api/client";
import { landingFor, useSession, useSignIn } from "../../shared/auth/session";
import { TextField } from "../../shared/ui/fields";

const schema = z.object({
  email: z.email({ error: "Ingresa un correo válido" }),
  password: z.string().min(1, { error: "Ingresa tu contraseña" }),
});

export function SignInPage() {
  const session = useSession();
  const signIn = useSignIn();
  const form = useForm({ resolver: zodResolver(schema), defaultValues: { email: "", password: "" } });
  const { errors } = form.formState;

  if (session.data) return <Navigate to={landingFor(session.data.role)} replace />;

  const failure =
    signIn.error instanceof ApiError && signIn.error.code === "invalid_credentials"
      ? "Correo o contraseña incorrectos."
      : signIn.error && errorMessage(signIn.error);

  return (
    <main className="auth-page">
      <section className="card">
        <p className="auth-brand">TransPort ERP</p>
        <h1>Iniciar sesión</h1>
        <form noValidate onSubmit={form.handleSubmit((values) => signIn.mutate(values))}>
          <TextField label="Correo" type="email" autoComplete="username" error={errors.email?.message} {...form.register("email")} />
          <TextField
            label="Contraseña"
            type="password"
            autoComplete="current-password"
            error={errors.password?.message}
            {...form.register("password")}
          />
          {failure && (
            <p role="alert" className="form-error">
              {failure}
            </p>
          )}
          <button type="submit" disabled={signIn.isPending}>
            Ingresar
          </button>
        </form>
      </section>
    </main>
  );
}
