import { useEffect, useRef, type ReactNode } from "react";

/**
 * A form beside the list it changes; a phone shows it alone. Not modal: jsdom
 * lacks showModal, and the list stays readable next to it. Focus enters on open
 * and returns to whatever opened it on close.
 */
export function Panel({ label, onClose, children }: { label: string; onClose: () => void; children: ReactNode }) {
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const opener = document.activeElement as HTMLElement | null;
    ref.current?.querySelector<HTMLElement>("input, select, textarea")?.focus();
    return () => opener?.focus();
  }, []);

  return (
    <dialog open ref={ref} className="panel" aria-label={label} onKeyDown={(e) => e.key === "Escape" && onClose()}>
      <button type="button" className="quiet panel-close" onClick={onClose}>
        Cerrar
      </button>
      {children}
    </dialog>
  );
}
