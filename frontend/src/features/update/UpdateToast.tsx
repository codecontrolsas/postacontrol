import { CircleAlertIcon, CircleArrowUpIcon, DownloadIcon, Loader2Icon, RefreshCwIcon } from "lucide-react";
import { useEffect, useState } from "react";
import { toast } from "sonner";
import * as svc from "../../../bindings/postacontrol/app/mailservice";
import type { UpdateState } from "../../../bindings/postacontrol/core/model/models";
import { Button } from "@/components/ui/button";
import { requestSettings } from "@/lib/events";
import { useUpdateState } from "@/lib/update";
import { ProgressBar } from "./ProgressBar";

const TOAST_ID = "app-update";

function content(s: UpdateState): { title: string; text: string } | null {
  switch (s.status) {
    case "available":
      return {
        title: "Hay una nueva actualización",
        text: `PostaControl ${s.version} está lista. Al actualizar, la app se reinicia.`,
      };
    case "downloading":
      return { title: `Descargando ${s.version}… ${s.progress}%`, text: "Podés seguir trabajando mientras tanto." };
    case "installing":
      return {
        title: `Instalando ${s.version}…`,
        text: s.platform === "windows" ? "La app se reinicia en un momento." : "El sistema te va a pedir la contraseña.",
      };
    case "ready":
      return { title: "Falta reiniciar", text: s.message || `PostaControl ${s.version} está lista para usar.` };
    case "error":
      // Una búsqueda que falla no molesta: se ve en Configuración.
      return s.version ? { title: "No se pudo actualizar", text: s.message } : null;
    default:
      return null;
  }
}

export function UpdateCard({ state, onLater }: { state: UpdateState; onLater: () => void }) {
  const c = content(state);
  if (!c) return null;
  const { status } = state;
  const busy = status === "downloading" || status === "installing";
  const Icon = busy ? Loader2Icon : status === "error" ? CircleAlertIcon : CircleArrowUpIcon;
  return (
    <div
      role="status"
      className="flex w-[356px] max-w-full items-start gap-3 rounded-lg border bg-popover p-4 text-sm text-popover-foreground shadow-lg"
    >
      <Icon
        aria-hidden
        className={`mt-0.5 size-4 shrink-0 ${status === "error" ? "text-destructive" : "text-primary"} ${busy ? "animate-spin" : ""}`}
      />
      <div className="min-w-0 flex-1 space-y-2">
        <div className="space-y-0.5">
          <p className="font-medium">{c.title}</p>
          <p className="text-muted-foreground">{c.text}</p>
        </div>
        {status === "downloading" ? <ProgressBar value={state.progress} /> : null}
        {busy ? null : (
          <div className="-ml-7 flex flex-wrap gap-1">
            {status === "ready" ? (
              <Button size="sm" onClick={() => void svc.RestartForUpdate()}>
                <RefreshCwIcon /> Reiniciar
              </Button>
            ) : (
              <Button size="sm" onClick={() => void svc.InstallUpdate()}>
                {status === "error" ? <RefreshCwIcon /> : <DownloadIcon />}
                {status === "error" ? "Reintentar" : "Actualizar ahora"}
              </Button>
            )}
            {status === "available" ? (
              <Button size="sm" variant="ghost" className="px-2" onClick={() => requestSettings("updates")}>
                Qué trae
              </Button>
            ) : null}
            <Button size="sm" variant="ghost" className="px-2" onClick={onLater}>
              Más tarde
            </Button>
          </div>
        )}
      </div>
    </div>
  );
}

// Aviso fijo en la esquina cuando hay una versión nueva. «Más tarde» lo
// esconde hasta que cambie la situación (otra versión, o se empieza a
// actualizar desde Configuración) o se vuelva a abrir la app.
export function UpdateToast() {
  const { data: state } = useUpdateState();
  const [hidden, setHidden] = useState("");
  const key = state ? `${state.version}:${state.status}` : "";

  useEffect(() => {
    if (!state || state.status === "checking") return;
    if (key === hidden || !content(state)) {
      toast.dismiss(TOAST_ID);
      return;
    }
    toast.custom(() => <UpdateCard state={state} onLater={() => setHidden(key)} />, {
      id: TOAST_ID,
      duration: Infinity,
      dismissible: false,
    });
  }, [state, key, hidden]);
  return null;
}
