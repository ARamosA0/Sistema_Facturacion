import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { api, errorMessage } from "../../shared/api/client";
import { useOrganizationId } from "../../shared/auth/session";
import { SelectField, TextField } from "../../shared/ui/fields";
import { Panel } from "../../shared/ui/Panel";

// Each provider defines its own credential fields, so the owner pastes them as a JSON object.
const credentials = z
  .string()
  .trim()
  .transform((raw, ctx) => {
    try {
      const value: unknown = JSON.parse(raw);
      if (value && typeof value === "object" && !Array.isArray(value)) return value as object;
    } catch {
      // reported below
    }
    ctx.addIssue({ code: "custom", message: 'Escribe las credenciales como un objeto JSON, p. ej. {"api_key": "…"}' });
    return z.NEVER;
  });

const issuerSchema = z.object({
  provider: z.string().min(1, { error: "Elige un proveedor" }),
  priority: z
    .string()
    .trim()
    .regex(/^\d{1,3}$/, { error: "Ingresa una prioridad de 1 a 100" })
    .transform(Number)
    .refine((n) => n >= 1 && n <= 100, { error: "Ingresa una prioridad de 1 a 100" }),
  enabled: z.boolean(),
  credentials,
});

const accountSchema = z.object({
  provider: z.string().min(1, { error: "Elige un proveedor" }),
  point_of_sale_id: z.string(),
  enabled: z.boolean(),
  credentials,
});

/** Owner: whether sales issue fiscal documents, the CPE issuers and the Yape/Plin accounts. */
export function IntegrationsPage() {
  const orgId = useOrganizationId();
  const client = useQueryClient();
  const keys = {
    settings: ["organizations", orgId, "fiscal-settings"],
    issuers: ["organizations", orgId, "fiscal-issuers"],
    accounts: ["organizations", orgId, "passenger-payment-providers"],
  };
  const points = useQuery({ queryKey: ["organizations", orgId, "points-of-sale"], queryFn: () => api.listPointsOfSale(orgId) });
  const settings = useQuery({ queryKey: keys.settings, queryFn: () => api.listFiscalSettings(orgId) });
  const issuers = useQuery({ queryKey: keys.issuers, queryFn: () => api.listFiscalIssuers(orgId) });
  const accounts = useQuery({ queryKey: keys.accounts, queryFn: () => api.listPaymentProviders(orgId) });
  const [panel, setPanel] = useState<"issuer" | "account" | null>(null);

  const issuing = settings.data?.find((s) => s.point_of_sale_id === null)?.issue_enabled ?? false;
  const [clicked, setClicked] = useState<boolean | null>(null); // shown at once, until the server answers
  const toggle = useMutation({
    mutationFn: (enabled: boolean) => api.setFiscalSetting(orgId, null, enabled),
    onSettled: () => setClicked(null),
    // The answer is the organization's row: put it in the list instead of waiting for a refetch.
    onSuccess: (row) =>
      client.setQueryData(keys.settings, (old: typeof settings.data) => [row, ...(old ?? []).filter((s) => s.point_of_sale_id !== null)]),
  });
  const pointName = new Map(points.data?.map((p) => [p.id, p.name]));
  const saved = (key: string[]) => () => {
    setPanel(null);
    return client.invalidateQueries({ queryKey: key });
  };

  return (
    <section className="split">
      <div>
        <div className="page-head">
          <h1>Integraciones</h1>
        </div>
        {[settings, issuers, accounts].map((q, i) => q.isError && <p key={i} role="alert" className="form-error">{errorMessage(q.error)}</p>)}

        <h2>Comprobantes electrónicos</h2>
        <div className="choice">
          <label>
            <input
              type="checkbox"
              checked={clicked ?? issuing}
              disabled={!settings.data}
              onChange={(e) => {
                setClicked(e.target.checked);
                toggle.mutate(e.target.checked);
              }}
            />{" "}
            Emitir comprobantes en las ventas
          </label>
        </div>
        <p className="muted">Con la emisión activa, cada venta pide boleta (con el DNI del pasajero) o factura (con RUC y razón social).</p>
        {toggle.isError && <p role="alert" className="form-error">{errorMessage(toggle.error)}</p>}

        <div className="section-head">
          <h2>Emisores de CPE</h2>
          <button type="button" className="secondary" aria-expanded={panel === "issuer"} onClick={() => setPanel("issuer")}>
            Agregar emisor
          </button>
        </div>
        {issuers.data?.configured.length === 0 && <p className="muted">Aún no hay emisores: los comprobantes esperan hasta que haya uno.</p>}
        {!!issuers.data?.configured.length && (
          <div className="table-scroll">
            <table className="cards">
              <thead>
                <tr>
                  <th scope="col">Emisor</th>
                  <th scope="col" className="num">Prioridad</th>
                  <th scope="col">Estado</th>
                </tr>
              </thead>
              <tbody>
                {issuers.data.configured.map((i) => (
                  <tr key={i.provider}>
                    <td>{i.provider}</td>
                    <td className="num" data-label="Prioridad">
                      {i.priority}
                    </td>
                    <td data-label="Estado">{i.enabled ? "Habilitado" : "Deshabilitado"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        <div className="section-head">
          <h2>Cobros Yape/Plin</h2>
          <button type="button" className="secondary" aria-expanded={panel === "account"} onClick={() => setPanel("account")}>
            Configurar cuenta
          </button>
        </div>
        {accounts.data?.configured.length === 0 && <p className="muted">Aún no hay cuentas: las ventas se cobran solo en efectivo.</p>}
        {!!accounts.data?.configured.length && (
          <div className="table-scroll">
            <table className="cards">
              <thead>
                <tr>
                  <th scope="col">Cobra</th>
                  <th scope="col">Proveedor</th>
                  <th scope="col">Estado</th>
                </tr>
              </thead>
              <tbody>
                {accounts.data.configured.map((a) => (
                  <tr key={`${a.point_of_sale_id}/${a.provider}`}>
                    <td>{a.point_of_sale_id ? (pointName.get(a.point_of_sale_id) ?? "Punto de venta") : "La organización"}</td>
                    <td data-label="Proveedor">{a.provider}</td>
                    <td data-label="Estado">{a.enabled ? "Habilitada" : "Deshabilitada"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {panel === "issuer" && (
        <Panel label="Agregar emisor" onClose={() => setPanel(null)}>
          <IssuerForm
            available={issuers.data?.available ?? []}
            next={(issuers.data?.configured.length ?? 0) + 1}
            onSaved={saved(keys.issuers)}
          />
        </Panel>
      )}
      {panel === "account" && (
        <Panel label="Configurar cuenta" onClose={() => setPanel(null)}>
          <AccountForm available={accounts.data?.available ?? []} points={points.data ?? []} onSaved={saved(keys.accounts)} />
        </Panel>
      )}
    </section>
  );
}

function IssuerForm({ available, next, onSaved }: { available: string[]; next: number; onSaved: () => void }) {
  const orgId = useOrganizationId();
  const form = useForm({
    resolver: zodResolver(issuerSchema),
    defaultValues: { provider: available[0] ?? "", priority: String(next), enabled: true, credentials: "" },
  });
  const save = useMutation({
    mutationFn: ({ provider, ...input }: z.output<typeof issuerSchema>) => api.configureFiscalIssuer(orgId, provider, input),
    onSuccess: onSaved,
  });
  const errors = form.formState.errors;

  return (
    <form noValidate onSubmit={form.handleSubmit((v) => save.mutate(v))}>
      <h2>Agregar emisor</h2>
      <SelectField label="Proveedor" error={errors.provider?.message} {...form.register("provider")}>
        {available.map((p) => (
          <option key={p}>{p}</option>
        ))}
      </SelectField>
      <TextField label="Prioridad" inputMode="numeric" error={errors.priority?.message} {...form.register("priority")} />
      <div className="choice">
        <label>
          <input type="checkbox" {...form.register("enabled")} /> Habilitado
        </label>
      </div>
      <TextField label="Credenciales (JSON)" autoComplete="off" error={errors.credentials?.message} {...form.register("credentials")} />
      {save.isError && <p role="alert" className="form-error">{errorMessage(save.error)}</p>}
      <button type="submit" disabled={save.isPending}>
        Guardar emisor
      </button>
    </form>
  );
}

function AccountForm(props: { available: string[]; points: { id: string; name: string }[]; onSaved: () => void }) {
  const orgId = useOrganizationId();
  const form = useForm({
    resolver: zodResolver(accountSchema),
    defaultValues: { provider: props.available[0] ?? "", point_of_sale_id: "", enabled: true, credentials: "" },
  });
  const save = useMutation({
    mutationFn: ({ provider, point_of_sale_id, ...input }: z.output<typeof accountSchema>) =>
      api.configurePaymentProvider(orgId, provider, { point_of_sale_id: point_of_sale_id || null, ...input }),
    onSuccess: props.onSaved,
  });
  const errors = form.formState.errors;

  return (
    <form noValidate onSubmit={form.handleSubmit((v) => save.mutate(v))}>
      <h2>Configurar cuenta</h2>
      <SelectField label="Cobra" {...form.register("point_of_sale_id")}>
        <option value="">La organización (todos sus puntos)</option>
        {props.points.map((p) => (
          <option key={p.id} value={p.id}>
            {p.name}
          </option>
        ))}
      </SelectField>
      <SelectField label="Proveedor" error={errors.provider?.message} {...form.register("provider")}>
        {props.available.map((p) => (
          <option key={p}>{p}</option>
        ))}
      </SelectField>
      <div className="choice">
        <label>
          <input type="checkbox" {...form.register("enabled")} /> Habilitada
        </label>
      </div>
      <TextField label="Credenciales (JSON)" autoComplete="off" error={errors.credentials?.message} {...form.register("credentials")} />
      {save.isError && <p role="alert" className="form-error">{errorMessage(save.error, { conflict: "Ya hay otra cuenta habilitada para ese punto." })}</p>}
      <button type="submit" disabled={save.isPending}>
        Guardar cuenta
      </button>
    </form>
  );
}
