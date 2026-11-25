import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { Link, useParams } from "react-router";
import { z } from "zod";
import { api, errorMessage } from "../../shared/api/client";
import { useOrganizationId } from "../../shared/auth/session";
import { formatDateTime } from "../../shared/format";
import { SelectField } from "../../shared/ui/fields";
import { ProfileFields, displayName, profileSchema, profileValues, statusLabel } from "./ProfileFields";

const schema = profileSchema.extend({ point_of_sale_id: z.uuid({ error: "Selecciona un punto de venta" }) });

/** Owner: a worker's data, its point of sale and whether it may sign in. */
export function WorkerPage() {
  const orgId = useOrganizationId();
  const { userId = "" } = useParams();
  const client = useQueryClient();
  const key = ["organizations", orgId, "users", userId];
  const worker = useQuery({ queryKey: key, queryFn: () => api.getUser(orgId, userId) });
  const points = useQuery({
    queryKey: ["organizations", orgId, "points-of-sale"],
    queryFn: () => api.listPointsOfSale(orgId),
  });
  const w = worker.data;
  const form = useForm({
    resolver: zodResolver(schema),
    values: w && { ...profileValues(w), point_of_sale_id: w.point_of_sale_id ?? "" },
    resetOptions: { keepDirtyValues: true }, // a refetch never discards what is being typed
  });
  const refresh = () => client.invalidateQueries({ queryKey: ["organizations", orgId, "users"] });
  const update = useMutation({
    mutationFn: (v: z.output<typeof schema>) => api.updateUser(orgId, userId, v),
    onSuccess: () => {
      form.reset(form.getValues()); // saved: nothing is dirty any more
      return refresh();
    },
  });
  const [confirming, setConfirming] = useState(false); // taking the access away closes its sessions: ask first
  const status = useMutation({
    mutationFn: (active: boolean) => (active ? api.reactivateUser(orgId, userId) : api.deactivateUser(orgId, userId)),
    onSuccess: () => {
      setConfirming(false);
      return refresh();
    },
  });

  return (
    <section>
      <h1>{w ? displayName(w) : "Trabajador"}</h1>
      <p>
        <Link to={w?.point_of_sale_id ? `/points-of-sale/${w.point_of_sale_id}` : "/points-of-sale"}>Volver al punto de venta</Link>
      </p>
      {worker.isPending && <p className="muted">Cargando…</p>}
      {worker.isError && <p role="alert" className="form-error">{errorMessage(worker.error)}</p>}
      {w && (
        <>
          <dl className="details">
            <dt>Correo</dt>
            <dd>{w.email}</dd>
            <dt>Estado</dt>
            <dd>{statusLabel(w.status)}</dd>
            <dt>Alta</dt>
            <dd>{formatDateTime(w.created_at)}</dd>
            {w.deactivated_at && (
              <>
                <dt>Baja</dt>
                <dd>{formatDateTime(w.deactivated_at)}</dd>
              </>
            )}
          </dl>
          <p>Caja abierta: {w.has_open_cash_session ? "sí" : "no"}</p>

          <form noValidate className="card" onSubmit={form.handleSubmit((v) => update.mutate(v))}>
            <h2>Datos</h2>
            <ProfileFields register={form.register} errors={form.formState.errors} />
            <SelectField label="Punto de venta" error={form.formState.errors.point_of_sale_id?.message} {...form.register("point_of_sale_id")}>
              <option value="">Selecciona…</option>
              {points.data?.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name}
                </option>
              ))}
            </SelectField>
            {update.isError && (
              <p role="alert" className="form-error">
                {errorMessage(update.error, {
                  cash_session_open: "Este trabajador tiene una caja abierta: ciérrala antes de cambiarlo de punto de venta.",
                })}
              </p>
            )}
            {update.isSuccess && (
              <p role="status" className="form-success">
                Cambios guardados.
              </p>
            )}
            <button type="submit" disabled={update.isPending}>
              Guardar cambios
            </button>
          </form>

          <div className="card">
            <h2>Acceso</h2>
            {status.isError && <p role="alert" className="form-error">{errorMessage(status.error)}</p>}
            {w.status === "active" && confirming && (
              <>
                <p>¿Dar de baja a {displayName(w)}? Se cerrarán sus sesiones y no podrá ingresar.</p>
                <button type="button" disabled={status.isPending} onClick={() => status.mutate(false)}>
                  Confirmar baja
                </button>{" "}
                <button type="button" className="quiet" onClick={() => setConfirming(false)}>
                  Cancelar
                </button>
              </>
            )}
            {w.status === "active" && !confirming && (
              <>
                <p className="muted">Dar de baja cierra sus sesiones y le impide ingresar.</p>
                <button type="button" className="secondary" onClick={() => setConfirming(true)}>
                  Dar de baja
                </button>
              </>
            )}
            {w.status !== "active" && (
              <button type="button" disabled={status.isPending} onClick={() => status.mutate(true)}>
                Reactivar
              </button>
            )}
          </div>
        </>
      )}
    </section>
  );
}
