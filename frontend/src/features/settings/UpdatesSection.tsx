import { DownloadIcon, Loader2Icon, RefreshCwIcon } from "lucide-react";
import { toast } from "sonner";
import * as svc from "../../../bindings/postacontrol/app/mailservice";
import type { UpdateState } from "../../../bindings/postacontrol/core/model/models";
import { Button } from "@/components/ui/button";
import { ProgressBar } from "@/features/update/ProgressBar";
import { errorMessage } from "@/lib/errors";
import { releaseNotes, updateBusy, useUpdateState } from "@/lib/update";
import { PageHeader } from "./SettingsPages";

const HOW: Record<string, string> = {
  rpm: "La app baja el paquete, comprueba que llegó bien y lo instala. El sistema te pide la contraseña de administrador y después la app se reinicia.",
  deb: "La app baja el paquete, comprueba que llegó bien y lo instala. El sistema te pide la contraseña de administrador y después la app se reinicia.",
  windows: "La app baja el instalador, comprueba que llegó bien, se cierra para instalarlo y se vuelve a abrir sola.",
};

function lastCheck(iso: string): string {
  if (!iso) return "Todavía no se buscó.";
  const when = new Date(iso).toLocaleString("es-AR", { dateStyle: "short", timeStyle: "short", hour12: false });
  return `Última búsqueda: ${when}.`;
}

function describe(s: UpdateState): { title: string; text: string } {
  switch (s.status) {
    case "checking":
      return { title: "Buscando actualizaciones…", text: "" };
    case "current":
      return { title: "PostaControl está al día", text: lastCheck(s.checkedAt) };
    case "available":
      return { title: `Hay una versión nueva: ${s.version}`, text: "Al actualizar, la app se reinicia." };
    case "downloading":
      return { title: `Descargando ${s.version}… ${s.progress}%`, text: "Podés seguir trabajando mientras tanto." };
    case "installing":
      return { title: `Instalando ${s.version}…`, text: "" };
    case "ready":
      return { title: "Falta reiniciar", text: s.message || `PostaControl ${s.version} está lista para usar.` };
    case "error":
      return { title: s.version ? "No se pudo actualizar" : "No se pudo buscar", text: s.message };
    default:
      return { title: "Buscar actualizaciones", text: lastCheck(s.checkedAt) };
  }
}

function Action({ state }: { state: UpdateState }) {
  const run = (fn: () => Promise<unknown>) => () => {
    fn().catch((e: unknown) => toast.error(errorMessage(e)));
  };
  if (state.status === "ready") {
    return (
      <Button onClick={run(svc.RestartForUpdate)}>
        <RefreshCwIcon /> Reiniciar
      </Button>
    );
  }
  if (state.status === "available" || (state.status === "error" && state.version)) {
    return (
      <Button onClick={run(svc.InstallUpdate)}>
        <DownloadIcon /> {state.status === "error" ? "Reintentar" : "Actualizar ahora"}
      </Button>
    );
  }
  const busy = updateBusy(state);
  return (
    <Button variant="outline" disabled={busy} onClick={run(svc.CheckUpdate)}>
      {busy ? <Loader2Icon className="animate-spin" /> : <RefreshCwIcon />} Buscar actualizaciones
    </Button>
  );
}

export function UpdatesSection() {
  const { data: state } = useUpdateState();
  const notes = state?.version ? releaseNotes(state.notes) : [];
  return (
    <section aria-labelledby="page-updates" className="space-y-4">
      <PageHeader
        id="page-updates"
        title="Actualizaciones"
        description="PostaControl busca una versión nueva cada vez que se abre y te avisa si hay una."
      />
      {!state ? null : (
        <>
          {state.platform ? (
            <div className="space-y-3 rounded-md border p-4">
              <div className="flex flex-wrap items-center justify-between gap-3">
                <div role="status" className="min-w-0 flex-1 space-y-0.5">
                  <p className="text-sm font-medium">{describe(state).title}</p>
                  <p className="text-sm text-muted-foreground">{describe(state).text}</p>
                </div>
                <Action state={state} />
              </div>
              {state.status === "downloading" ? <ProgressBar value={state.progress} /> : null}
            </div>
          ) : (
            <p className="rounded-md border p-4 text-sm text-muted-foreground">
              Esta copia no se instaló con un paquete de PostaControl, así que no se actualiza desde acá.
            </p>
          )}
          {notes.length > 0 ? (
            <div className="space-y-2">
              <h3 className="text-sm font-medium">Qué trae la {state.version}</h3>
              <div className="space-y-1.5 text-sm text-muted-foreground">
                {notes.map((n, i) =>
                  n.kind === "heading" ? (
                    <h4 key={i} className="pt-2 font-medium text-foreground">
                      {n.text}
                    </h4>
                  ) : (
                    <p key={i} className={n.kind === "item" ? "relative pl-4 before:absolute before:left-1 before:content-['•']" : undefined}>
                      {n.text}
                    </p>
                  ),
                )}
              </div>
            </div>
          ) : null}
          <dl className="divide-y text-sm">
            <div className="flex justify-between gap-4 py-3">
              <dt className="font-medium">Versión instalada</dt>
              <dd className="font-mono text-muted-foreground">{state.current}</dd>
            </div>
            {HOW[state.platform] ? (
              <div className="space-y-1 py-3">
                <dt className="font-medium">Cómo se actualiza</dt>
                <dd className="text-muted-foreground">{HOW[state.platform]}</dd>
              </div>
            ) : null}
          </dl>
        </>
      )}
    </section>
  );
}
