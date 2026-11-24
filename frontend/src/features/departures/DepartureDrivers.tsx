import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { api, errorMessage } from "../../shared/api/client";
import { useOrganizationId } from "../../shared/auth/session";
import { SelectField } from "../../shared/ui/fields";

const name = (d: { first_name: string; last_name: string }) => `${d.first_name} ${d.last_name}`;

/** Owner: the drivers of one departure; assigns active drivers and removes them. */
export function DepartureDrivers({ departureId, label }: { departureId: string; label: string }) {
  const orgId = useOrganizationId();
  const client = useQueryClient();
  const key = ["organizations", orgId, "departures", departureId, "drivers"];
  const assigned = useQuery({ queryKey: key, queryFn: () => api.departureDrivers(orgId, departureId) });
  const drivers = useQuery({ queryKey: ["organizations", orgId, "drivers"], queryFn: () => api.listDrivers(orgId) });
  const [choice, setChoice] = useState("");
  const change = useMutation({
    mutationFn: ({ driverId, assign }: { driverId: string; assign: boolean }) =>
      assign ? api.assignDriver(orgId, departureId, driverId) : api.unassignDriver(orgId, departureId, driverId),
    onSuccess: () => {
      setChoice("");
      return client.invalidateQueries({ queryKey: key });
    },
  });
  const taken = new Set(assigned.data?.map((d) => d.id));
  const available = drivers.data?.filter((d) => d.active && !taken.has(d.id)) ?? [];

  return (
    <div className="card" role="region" aria-label={`Conductores de la salida ${label}`}>
      <h2>Conductores</h2>
      <p className="muted">{label}</p>
      {assigned.isError && <p role="alert" className="form-error">{errorMessage(assigned.error)}</p>}
      {assigned.data?.length === 0 && <p className="muted">Sin conductores asignados.</p>}
      {!!assigned.data?.length && (
        <ul>
          {assigned.data.map((d) => (
            <li key={d.id}>
              {name(d)}{" "}
              <button
                type="button"
                className="secondary"
                disabled={change.isPending}
                onClick={() => change.mutate({ driverId: d.id, assign: false })}
              >
                Quitar
              </button>
            </li>
          ))}
        </ul>
      )}
      <SelectField label="Agregar conductor" value={choice} onChange={(e) => setChoice(e.target.value)}>
        <option value="">Selecciona…</option>
        {available.map((d) => (
          <option key={d.id} value={d.id}>
            {name(d)}
          </option>
        ))}
      </SelectField>
      {change.isError && <p role="alert" className="form-error">{errorMessage(change.error)}</p>}
      <button type="button" disabled={!choice || change.isPending} onClick={() => change.mutate({ driverId: choice, assign: true })}>
        Asignar
      </button>
    </div>
  );
}
