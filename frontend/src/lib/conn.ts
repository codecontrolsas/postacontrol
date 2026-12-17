import type { Account, ConnStatus } from "../../bindings/postacontrol/core/model/models";
import { relativeDate } from "./format";

export type ConnLevel = "connecting" | "online" | "slow" | "partial" | "offline" | "auth";

const accountName = (a: Account) => a.displayName || a.email;

// Lo que dice el indicador de todas las cuentas juntas: manda lo más grave, y
// si hay una sola cuenta sin respuesta la nombra. null si todavía no hay nada que
// mostrar (sin cuentas, o sin respuesta del núcleo).
export function connSummary(
  accounts: Account[],
  statuses: ConnStatus[],
): { level: ConnLevel; label: string } | null {
  const rows = accounts.flatMap((a) => {
    const s = statuses.find((x) => x.accountId === a.id);
    return s ? [{ name: accountName(a), state: s.state as string }] : [];
  });
  if (rows.length === 0) return null;
  const having = (state: string) => rows.filter((r) => r.state === state);

  const down = having("offline");
  if (down.length === rows.length) return { level: "offline", label: "Sin conexión" };
  if (down.length === 1) return { level: "partial", label: `${down[0].name} no responde` };
  if (down.length > 1) return { level: "partial", label: `${down.length} cuentas no responden` };

  // Sin nombrarla: no entra en la barra. El panel dice cuál es.
  if (having("auth").length > 0) return { level: "auth", label: "Contraseña rechazada" };

  if (having("slow").length > 0) return { level: "slow", label: "Conexión lenta" };
  if (having("connecting").length > 0) return { level: "connecting", label: "Conectando…" };
  return { level: "online", label: "Conectado" };
}

const secondsFmt = new Intl.NumberFormat("es", { maximumFractionDigits: 1 });

function formatLatency(ms: number): string {
  return ms < 1000 ? `${ms} ms` : `${secondsFmt.format(ms / 1000)} s`;
}

// El detalle de una cuenta en el panel del indicador.
export function connDetail(s: ConnStatus, now = new Date()): string {
  const latency = s.latencyMs > 0 ? ` · ${formatLatency(s.latencyMs)}` : "";
  switch (s.state as string) {
    case "online":
      return `Conectada${latency}`;
    case "slow":
      return `Lenta${latency}`;
    case "offline":
      return `No responde${s.lastOk ? ` · última conexión: ${relativeDate(s.lastOk, now)}` : ""}`;
    case "auth":
      return "El servidor rechazó la contraseña";
    default:
      return "Conectando…";
  }
}
