import { z } from "zod";

/** "45.5" → 4550 céntimos, with exact string arithmetic (no floating point). */
export function toCents(soles: string): number {
  const [whole, fraction = ""] = soles.split(".");
  return Number(whole) * 100 + Number(fraction.padEnd(2, "0"));
}

export function formatSoles(cents: number): string {
  return `${cents < 0 ? "-" : ""}S/ ${(Math.abs(cents) / 100).toFixed(2)}`;
}

export function formatDateTime(iso: string): string {
  return new Date(iso).toLocaleString("es-PE", { dateStyle: "medium", timeStyle: "short" });
}

export const formatDate = (iso: string) => new Date(iso).toLocaleDateString("es-PE", { dateStyle: "medium" });

export const formatTime = (iso: string) => new Date(iso).toLocaleTimeString("es-PE", { timeStyle: "short" });

/** "martes, 15 de enero": the heading over one day's departures. */
export const formatDay = (iso: string) =>
  new Date(iso).toLocaleDateString("es-PE", { weekday: "long", day: "numeric", month: "long" });

/** A cash count difference (declared − expected) labelled as shortage or surplus. */
export function formatDifference(cents: number): string {
  return formatSoles(cents) + (cents < 0 ? " (faltante)" : cents > 0 ? " (sobrante)" : "");
}

/** Form field for a non-negative amount typed in soles; outputs céntimos. */
export const solesInput = (message: string) =>
  z
    .string()
    .trim()
    .regex(/^\d{1,7}(\.\d{1,2})?$/, { error: message })
    .transform(toCents);
