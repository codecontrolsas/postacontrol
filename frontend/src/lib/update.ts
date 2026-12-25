import { useQuery } from "@tanstack/react-query";
import * as svc from "../../bindings/postacontrol/app/mailservice";
import type { UpdateState } from "../../bindings/postacontrol/core/model/models";

export const UPDATE_KEY = ["update-state"];

// Estado de la actualización de la app. Los cambios llegan por el evento
// app:update-changed (lib/events.ts), que escribe en esta misma consulta.
export function useUpdateState() {
  return useQuery({ queryKey: UPDATE_KEY, queryFn: () => svc.UpdateState(), staleTime: Infinity });
}

export function updateBusy(s: UpdateState | undefined): boolean {
  return s?.status === "checking" || s?.status === "downloading" || s?.status === "installing";
}

export type NoteLine = { kind: "heading" | "item" | "text"; text: string };

// Las novedades de las notas del release, en texto plano: se corta en la parte
// de instalación, que acá no hace falta, y se sacan las marcas de Markdown.
export function releaseNotes(markdown: string): NoteLine[] {
  const lines: NoteLine[] = [];
  for (const raw of markdown.split(/\r?\n/)) {
    const line = raw.trim();
    if (/^#+\s+(instalación|verificar la descarga)/i.test(line)) break;
    const text = line
      .replace(/^(#+|[-*])\s+/, "")
      .replace(/\*\*(.+?)\*\*/g, "$1")
      .replace(/`(.+?)`/g, "$1")
      .replace(/\[(.+?)\]\(.+?\)/g, "$1");
    if (!text) continue;
    lines.push({ kind: /^#+\s/.test(line) ? "heading" : /^[-*]\s/.test(line) ? "item" : "text", text });
  }
  return lines;
}
