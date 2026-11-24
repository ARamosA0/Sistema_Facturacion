import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { api, errorMessage } from "../../shared/api/client";
import { useOrganizationId } from "../../shared/auth/session";
import { solesInput } from "../../shared/format";
import { TextField } from "../../shared/ui/fields";
import { currentDayKey } from "./businessDay";
import { currentSessionKey } from "./currentSession";

const schema = z.object({ amount: solesInput("Ingresa un monto en soles, p. ej. 50.00") });

/** Opens the worker's register with the counted cash, inside the point's open business day. */
export function OpenRegisterForm({ onOpened }: { onOpened?: () => void }) {
  const orgId = useOrganizationId();
  const client = useQueryClient();
  const form = useForm({ resolver: zodResolver(schema), defaultValues: { amount: "" } });
  const open = useMutation({
    mutationFn: (v: z.output<typeof schema>) => api.openCashSession(orgId, v.amount),
    onSuccess: (session) => {
      onOpened?.();
      client.setQueryData(currentSessionKey(orgId), session);
    },
    // business_day_not_open: another worker may have closed the day meanwhile.
    onError: () => client.invalidateQueries({ queryKey: currentDayKey(orgId) }),
  });

  return (
    <form noValidate className="card" onSubmit={form.handleSubmit((v) => open.mutate(v))}>
      <h2>Abrir caja</h2>
      <TextField
        label="Monto inicial (S/)"
        inputMode="decimal"
        error={form.formState.errors.amount?.message}
        {...form.register("amount")}
      />
      {open.isError && (
        <p role="alert" className="form-error">
          {errorMessage(open.error, { conflict: "Ya hay una caja abierta en tu punto de venta." })}
        </p>
      )}
      <button type="submit" disabled={open.isPending}>
        Abrir caja
      </button>
    </form>
  );
}
